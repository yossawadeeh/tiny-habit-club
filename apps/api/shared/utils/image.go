package utils

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png" // register PNG decoder
	"net/http"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

// MaxAvatarBytes is the upload limit for profile pictures (F2 AC5).
const MaxAvatarBytes = 2 << 20

// AvatarMaxSide is the largest width/height of a stored avatar (F2 AC6).
const AvatarMaxSide = 256

var (
	ErrImageType     = errors.New("unsupported image")
	ErrImageTooLarge = errors.New("image too large")
)

// ProcessedImage is an image ready to store.
type ProcessedImage struct {
	Data        []byte
	ContentType string
}

// allowedTypes are sniffed from the bytes, never taken from the file name.
var allowedTypes = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// ProcessAvatar validates and normalizes a profile picture:
// JPG/PNG/WebP only (sniffed from content), ≤ 2 MB, center-cropped to a
// square no bigger than 256×256, re-encoded as JPEG. Re-encoding from pixels
// drops all metadata, including EXIF/GPS.
func ProcessAvatar(data []byte) (ProcessedImage, error) {
	if len(data) > MaxAvatarBytes {
		return ProcessedImage{}, ErrImageTooLarge
	}
	if len(data) == 0 || !allowedTypes[http.DetectContentType(data)] {
		return ProcessedImage{}, ErrImageType
	}
	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return ProcessedImage{}, ErrImageType
	}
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
