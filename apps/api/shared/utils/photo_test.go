package utils

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

// withOrientation inserts a minimal Exif APP1 segment whose IFD0 holds only
// the Orientation tag (0x0112), big-endian, the way phones store rotation.
func withOrientation(jpg []byte, orientation uint16) []byte {
	var tiff bytes.Buffer
	tiff.WriteString("MM\x00\x2a")
	_ = binary.Write(&tiff, binary.BigEndian, uint32(8)) // IFD0 offset
	_ = binary.Write(&tiff, binary.BigEndian, uint16(1)) // 1 entry
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0x0112))
	_ = binary.Write(&tiff, binary.BigEndian, uint16(3)) // SHORT
	_ = binary.Write(&tiff, binary.BigEndian, uint32(1))
	_ = binary.Write(&tiff, binary.BigEndian, orientation)
	_ = binary.Write(&tiff, binary.BigEndian, uint16(0)) // padding
	_ = binary.Write(&tiff, binary.BigEndian, uint32(0)) // no next IFD
	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	seg := []byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	out = append(out, payload...)
	return append(out, jpg[2:]...)
}

// leftRedJPEG is w×h with the left quarter red and the rest blue.
func leftRedJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			c := color.RGBA{0, 0, 255, 255}
			if x < w/4 {
				c = color.RGBA{255, 0, 0, 255}
			}
			img.Set(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func decodeJPEGSize(t *testing.T, data []byte) (int, int) {
	t.Helper()
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if format != "jpeg" {
		t.Fatalf("format %s, want jpeg", format)
	}
	return cfg.Width, cfg.Height
}

func TestCheckInPhotoRejectsAFakeJPEG(t *testing.T) {
	_, err := ProcessCheckInPhoto([]byte("this is a text file renamed to photo.jpg"))
	if !errors.Is(err, ErrImageType) {
		t.Fatalf("err = %v, want ErrImageType (E15)", err)
	}
}

func TestCheckInPhotoOver10MBIsTooLarge(t *testing.T) {
	if _, err := ProcessCheckInPhoto(make([]byte, MaxImageBytes+1)); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("10 MB + 1: err = %v, want ErrImageTooLarge", err)
	}
}

func TestCheckInPhotoIsShrunkTo1280OnTheLongSide(t *testing.T) {
	out, err := ProcessCheckInPhoto(encodeJPEG(t, 4000, 3000))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := decodeJPEGSize(t, out.Data); w != 1280 || h != 960 {
		t.Fatalf("got %d×%d, want 1280×960", w, h)
	}
	if out.ContentType != "image/jpeg" || out.Width != 1280 || out.Height != 960 {
		t.Fatalf("got %s %d×%d", out.ContentType, out.Width, out.Height)
	}
}

func TestCheckInPhotoSmallImagesAreNotEnlarged(t *testing.T) {
	out, err := ProcessCheckInPhoto(encodePNG(t, 300, 200))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := decodeJPEGSize(t, out.Data); w != 300 || h != 200 {
		t.Fatalf("got %d×%d, want 300×200", w, h)
	}
}

func TestCheckInPhotoDropsEXIF(t *testing.T) {
	out, err := ProcessCheckInPhoto(withEXIF(encodeJPEG(t, 64, 48)))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out.Data, []byte("Exif")) || bytes.Contains(out.Data, []byte("GPS")) {
		t.Fatal("EXIF/GPS still present")
	}
}

func TestCheckInPhotoAppliesEXIFOrientation(t *testing.T) {
	// A phone held upright stores a landscape image with orientation 6
	// ("rotate 90° clockwise to display"). Dropping EXIF must not lose that.
	src := leftRedJPEG(t, 80, 40)
	out, err := ProcessCheckInPhoto(withOrientation(src, 6))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := decodeJPEGSize(t, out.Data); w != 40 || h != 80 {
		t.Fatalf("got %d×%d, want 40×80 (rotated)", w, h)
	}
	img, _, err := image.Decode(bytes.NewReader(out.Data))
	if err != nil {
		t.Fatal(err)
	}
	// After a clockwise turn the red left edge is at the top.
	if r, _, b, _ := img.At(20, 5).RGBA(); r < b {
		t.Fatalf("top is not red (r=%d b=%d): rotated the wrong way", r>>8, b>>8)
	}
	if r, _, b, _ := img.At(20, 70).RGBA(); r > b {
		t.Fatalf("bottom is red (r=%d b=%d)", r>>8, b>>8)
	}
}

func TestCheckInPhotoOrientationCounterClockwise(t *testing.T) {
	out, err := ProcessCheckInPhoto(withOrientation(leftRedJPEG(t, 80, 40), 8))
	if err != nil {
		t.Fatal(err)
	}
	img, _, _ := image.Decode(bytes.NewReader(out.Data))
	// Orientation 8 turns counter-clockwise: the red left edge ends up at the bottom.
	if r, _, b, _ := img.At(20, 75).RGBA(); r < b {
		t.Fatalf("bottom is not red (r=%d b=%d)", r>>8, b>>8)
	}
}

// hugePNG is a valid PNG header that claims w×h pixels, followed by almost no
// pixel data: a tiny file that would make a full decode allocate w*h*4 bytes.
func hugePNG(t *testing.T, w, h uint32) []byte {
	t.Helper()
	var small bytes.Buffer
	if err := png.Encode(&small, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	data := small.Bytes()
	// IHDR data starts at byte 16 (8 signature + 4 length + 4 type); CRC follows its 13 bytes.
	binary.BigEndian.PutUint32(data[16:], w)
	binary.BigEndian.PutUint32(data[20:], h)
	binary.BigEndian.PutUint32(data[29:], crc32.ChecksumIEEE(data[12:29]))
	return data
}

func TestImagesWithTooManyPixelsAreRejectedBeforeDecoding(t *testing.T) {
	huge := hugePNG(t, 16000, 16000) // 256 MP in a few bytes
	if _, err := ProcessCheckInPhoto(huge); !errors.Is(err, ErrImageDimensions) {
		t.Fatalf("check-in photo: err = %v, want ErrImageDimensions", err)
	}
	if _, err := ProcessAvatar(huge); !errors.Is(err, ErrImageDimensions) {
		t.Fatalf("avatar: err = %v, want ErrImageDimensions", err)
	}
}

func TestCheckInPhotoOfExactly10MBIsAccepted(t *testing.T) {
	jpg := encodeJPEG(t, 400, 300)
	padded := append(jpg, make([]byte, MaxImageBytes-len(jpg))...) // decoders ignore bytes after EOI
	if _, err := ProcessCheckInPhoto(padded); err != nil {
		t.Fatalf("a real 10 MB image: %v", err)
	}
}

// A file that fits the 10 MB limit can still be a decompression bomb, so the
// pixel cap is checked from the header before any decoding (task 071).
func TestHugeImageUnderTheByteLimitIsRejectedBeforeDecoding(t *testing.T) {
	bomb := append(hugePNG(t, 20000, 20000), make([]byte, 9<<20)...) // 400 MP, ~9 MB on the wire
	if len(bomb) > MaxImageBytes {
		t.Fatalf("bomb is %d bytes, the point is that it fits the byte limit", len(bomb))
	}
	if _, err := ProcessCheckInPhoto(bomb); !errors.Is(err, ErrImageDimensions) {
		t.Fatalf("check-in photo: err = %v, want ErrImageDimensions", err)
	}
	if _, err := ProcessAvatar(bomb); !errors.Is(err, ErrImageDimensions) {
		t.Fatalf("avatar: err = %v, want ErrImageDimensions", err)
	}
	if n := len(processSlots); n != 0 {
		t.Fatalf("%d processing slots taken: the bomb must be refused before one is used", n)
	}
}

func TestProcessingSlotIsHeldUntilTheImageIsEncoded(t *testing.T) {
	if _, err := ProcessCheckInPhoto(withOrientation(encodeJPEG(t, 300, 200), 6)); err != nil {
		t.Fatal(err)
	}
	if _, err := ProcessCheckInPhoto([]byte("not an image")); err == nil {
		t.Fatal("want an error")
	}
	if n := len(processSlots); n != 0 {
		t.Fatalf("%d slots still taken after processing, want 0", n)
	}
}

func TestPixelCapAllowsA24MPPhoneShape(t *testing.T) {
	if _, err := ProcessCheckInPhoto(hugePNG(t, 5712, 4284)); errors.Is(err, ErrImageDimensions) {
		t.Fatal("a 24 MP photo must not be refused for its dimensions")
	}
	if _, err := ProcessCheckInPhoto(hugePNG(t, 5001, 5000)); !errors.Is(err, ErrImageDimensions) {
		t.Fatalf("just over 25 MP: err = %v, want ErrImageDimensions", err)
	}
}
