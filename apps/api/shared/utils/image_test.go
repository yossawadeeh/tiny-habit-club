package utils

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func encodePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), 100, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func encodeJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// withEXIF inserts an APP1 Exif segment (as cameras do, carrying GPS) after SOI.
func withEXIF(jpg []byte) []byte {
	exif := []byte("Exif\x00\x00GPS-LATITUDE-13.7563")
	seg := []byte{0xFF, 0xE1, byte((len(exif) + 2) >> 8), byte(len(exif) + 2)}
	out := append([]byte{}, jpg[:2]...)
	out = append(out, seg...)
	out = append(out, exif...)
	return append(out, jpg[2:]...)
}

func decodeSize(t *testing.T, b []byte) (int, int) {
	t.Helper()
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Width, cfg.Height
}

func TestProcessAvatarCropsToSquareAndShrinks(t *testing.T) {
	out, err := ProcessAvatar(encodePNG(t, 800, 400))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := decodeSize(t, out.Data); w != 256 || h != 256 {
		t.Fatalf("got %dx%d, want 256x256", w, h)
	}
	if out.ContentType != "image/jpeg" {
		t.Fatalf("content type %q", out.ContentType)
	}
}

func TestProcessAvatarDoesNotUpscaleSmallImages(t *testing.T) {
	out, err := ProcessAvatar(encodeJPEG(t, 120, 90))
	if err != nil {
		t.Fatal(err)
	}
	if w, h := decodeSize(t, out.Data); w != 90 || h != 90 {
		t.Fatalf("got %dx%d, want 90x90 (square, not upscaled)", w, h)
	}
}

func TestProcessAvatarRemovesEXIF(t *testing.T) {
	in := withEXIF(encodeJPEG(t, 300, 300))
	if !bytes.Contains(in, []byte("GPS-LATITUDE")) {
		t.Fatal("test setup: EXIF not inserted")
	}
	out, err := ProcessAvatar(in)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(out.Data, []byte("Exif")) || bytes.Contains(out.Data, []byte("GPS-LATITUDE")) {
		t.Fatal("EXIF/GPS data survived processing")
	}
}

func TestProcessAvatarRejectsNonImagesWhateverTheName(t *testing.T) {
	for name, data := range map[string][]byte{
		"text pretending to be jpg": []byte("hello, I am photo.jpg"),
		"gif":                       []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"empty":                     {},
	} {
		if _, err := ProcessAvatar(data); !errors.Is(err, ErrImageType) {
			t.Fatalf("%s: got %v, want ErrImageType", name, err)
		}
	}
}

func TestProcessAvatarRejectsFilesOverTenMegabytes(t *testing.T) {
	// [C #71]: one limit for every image upload, 10 MB.
	if MaxImageBytes != 10*1024*1024 {
		t.Fatalf("MaxImageBytes = %d, want 10 MB", MaxImageBytes)
	}
	png := encodePNG(t, 10, 10)
	over := append(append([]byte{}, png...), make([]byte, MaxImageBytes-len(png)+1)...)
	if _, err := ProcessAvatar(over); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("10 MB + 1: got %v, want ErrImageTooLarge", err)
	}
	// An old-limit-sized (2 MB, and 5 MB) real image is fine now.
	for _, size := range []int{2 << 20, 5 << 20} {
		ok := append(append([]byte{}, png...), make([]byte, size-len(png)+1)...)
		if _, err := ProcessAvatar(ok); err != nil {
			t.Fatalf("%d bytes: %v, want accepted", len(ok), err)
		}
	}
}

func TestProcessAvatarOfExactly10MBIsAccepted(t *testing.T) {
	jpg := encodeJPEG(t, 300, 300)
	padded := append(jpg, make([]byte, MaxImageBytes-len(jpg))...) // decoders ignore bytes after EOI
	if len(padded) != MaxImageBytes {
		t.Fatalf("test image is %d bytes", len(padded))
	}
	if _, err := ProcessAvatar(padded); err != nil {
		t.Fatalf("a real 10 MB image: %v", err)
	}
}

func TestImageTooLargeMessageNamesTheLimit(t *testing.T) {
	if ImageTooLargeMessage != "ไฟล์ต้องมีขนาดไม่เกิน 10 MB" {
		t.Fatalf("ImageTooLargeMessage = %q", ImageTooLargeMessage)
	}
}

func TestProcessAvatarRejectsCorruptImageOfAllowedType(t *testing.T) {
	jpg := encodeJPEG(t, 50, 50)
	if _, err := ProcessAvatar(jpg[:len(jpg)/3]); !errors.Is(err, ErrImageType) {
		t.Fatalf("got %v, want ErrImageType", err)
	}
}
