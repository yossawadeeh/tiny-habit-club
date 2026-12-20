package utils

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

// MaxImageBytes is the one size limit of every image upload: profile pictures
// (F2 AC5) and check-in photos (US-6.1 AC1.2), 10 MB since [C #71]. The
// handlers' body limit, the checks below, the Thai message and the API docs
// all come from it so they can't disagree.
const MaxImageBytes = 10 << 20

// MaxImageMB is MaxImageBytes in megabytes, for messages and docs.
const MaxImageMB = MaxImageBytes >> 20

// ImageTooLargeMessage is what the user reads when a file is over the limit.
var ImageTooLargeMessage = fmt.Sprintf("ไฟล์ต้องมีขนาดไม่เกิน %d MB", MaxImageMB)

// AvatarMaxSide is the largest width/height of a stored avatar (F2 AC6).
const AvatarMaxSide = 256

var (
	ErrImageType     = errors.New("unsupported image")
	ErrImageTooLarge = errors.New("image too large")
	// ErrImageDimensions: more pixels than we are willing to decode.
	ErrImageDimensions = errors.New("image has too many pixels")
)

// ProcessedImage is an image ready to store.
type ProcessedImage struct {
	Data          []byte
	ContentType   string
	Width, Height int
}

// MaxImagePixels caps what we decode. The byte limits only cap the
// compressed size: a 1 MB PNG can claim 16000×16000 pixels and need gigabytes
// once decoded, so dimensions are read from the header first. 25 MP still
// fits phone photos (a 24 MP iPhone photo is 5712×4284); decoded it is up to
// ~100 MB (8-bit RGBA) or ~200 MB (16-bit PNG), plus a copy when EXIF
// orientation turns it.
const MaxImagePixels = 25_000_000

// processSlots limits how many uploads are processed at the same time, from
// decode to encode, so a burst of large photos can't exhaust memory.
var processSlots = make(chan struct{}, 2)

// decodeImage checks the header's dimensions, takes a processing slot and
// decodes. The caller must call release once it no longer needs the pixels.
func decodeImage(data []byte) (img image.Image, format string, release func(), err error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, "", nil, ErrImageType
	}
	if int64(cfg.Width)*int64(cfg.Height) > MaxImagePixels {
		return nil, "", nil, ErrImageDimensions
	}
	processSlots <- struct{}{}
	release = func() { <-processSlots }
	src, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		release()
		return nil, "", nil, ErrImageType
	}
	return src, format, release, nil
}

// allowedTypes are sniffed from the bytes, never taken from the file name.
var allowedTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// ProcessAvatar validates and normalizes a profile picture:
// JPG/PNG/WebP only (sniffed from content), ≤ 10 MB, center-cropped to a
// square no bigger than 256×256, re-encoded as JPEG. Re-encoding from pixels
// drops all metadata, including EXIF/GPS.
func ProcessAvatar(data []byte) (ProcessedImage, error) {
	if len(data) > MaxImageBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if len(data) == 0 || !allowedTypes[http.DetectContentType(data)] {
		return ProcessedImage{}, ErrImageType
	}
	src, _, release, err := decodeImage(data)
	if err != nil {
		return ProcessedImage{}, err
	}
	defer release()
	square := centerSquare(src.Bounds())
	side := square.Dx()
	if side > AvatarMaxSide {
		side = AvatarMaxSide
	}
	dst := image.NewRGBA(image.Rect(0, 0, side, side))
	// White background so transparent PNG/WebP don't turn black in JPEG.
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, square, xdraw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 85}); err != nil {
		return ProcessedImage{}, err
	}
	return ProcessedImage{Data: buf.Bytes(), ContentType: "image/jpeg"}, nil
}

func centerSquare(b image.Rectangle) image.Rectangle {
	side := b.Dx()
	if b.Dy() < side {
		side = b.Dy()
	}
	x0 := b.Min.X + (b.Dx()-side)/2
	y0 := b.Min.Y + (b.Dy()-side)/2
	return image.Rect(x0, y0, x0+side, y0+side)
}

// CheckInPhotoMaxSide is the longest side of a stored check-in photo (US-6.1 AC1.2).
const CheckInPhotoMaxSide = 1280

// ProcessCheckInPhoto validates and normalizes a check-in photo (US-6.1
// AC1.2, E15): JPG/PNG/WebP only (sniffed from content), ≤ 10 MB, turned
// upright from the EXIF orientation, shrunk so the longest side is ≤ 1,280 px
// (never enlarged), re-encoded as JPEG. Re-encoding from pixels drops all
// metadata, including EXIF/GPS. HEIC is converted to JPEG by the browser
// before upload (task 013 Notes).
func ProcessCheckInPhoto(data []byte) (ProcessedImage, error) {
	if len(data) > MaxImageBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if len(data) == 0 || !allowedTypes[http.DetectContentType(data)] {
		return ProcessedImage{}, ErrImageType
	}
	src, format, release, err := decodeImage(data)
	if err != nil {
		return ProcessedImage{}, err
	}
	defer release()
	if format == "jpeg" {
		src = applyOrientation(src, jpegOrientation(data))
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if long := max(w, h); long > CheckInPhotoMaxSide {
		w = max(1, w*CheckInPhotoMaxSide/long)
		h = max(1, h*CheckInPhotoMaxSide/long)
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	// White background so transparent PNG/WebP don't turn black in JPEG.
	draw.Draw(dst, dst.Bounds(), &image.Uniform{C: color.White}, image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)

	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 82}); err != nil {
		return ProcessedImage{}, err
	}
	return ProcessedImage{Data: buf.Bytes(), ContentType: "image/jpeg", Width: w, Height: h}, nil
}

// jpegOrientation reads the EXIF Orientation tag (1–8) from a JPEG, or 1 when
// there is none or it can't be read. Only IFD0 is looked at.
func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(data); {
		if data[i] != 0xFF {
			return 1
		}
		marker := data[i+1]
		if marker == 0xDA || marker == 0xD9 { // start of scan / end of image
			return 1
		}
		size := int(binary.BigEndian.Uint16(data[i+2 : i+4]))
		if size < 2 || i+2+size > len(data) {
			return 1
		}
		seg := data[i+4 : i+2+size]
		if marker == 0xE1 && len(seg) > 6 && string(seg[:6]) == "Exif\x00\x00" {
			return tiffOrientation(seg[6:])
		}
		i += 2 + size
	}
	return 1
}

func tiffOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 1
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 1
	}
	ifd := int(order.Uint32(tiff[4:8]))
	if ifd < 8 || ifd+2 > len(tiff) {
		return 1
	}
	n := int(order.Uint16(tiff[ifd : ifd+2]))
	for k := 0; k < n; k++ {
		e := ifd + 2 + 12*k
		if e+12 > len(tiff) {
			return 1
		}
		if order.Uint16(tiff[e:e+2]) == 0x0112 {
			if v := int(order.Uint16(tiff[e+8 : e+10])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

// applyOrientation turns img upright for EXIF orientation o (2–8 mirror
// and/or rotate; 1 = as stored).
func applyOrientation(img image.Image, o int) image.Image {
	if o <= 1 || o > 8 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if o >= 5 { // 5–8 swap width and height
		dw, dh = h, w
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch o {
			case 2: // mirror horizontally
				dx, dy = w-1-x, y
			case 3: // rotate 180°
				dx, dy = w-1-x, h-1-y
			case 4: // mirror vertically
				dx, dy = x, h-1-y
			case 5: // transpose
				dx, dy = y, x
			case 6: // rotate 90° clockwise
				dx, dy = h-1-y, x
			case 7: // transverse
				dx, dy = h-1-y, w-1-x
			case 8: // rotate 90° counter-clockwise
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}
