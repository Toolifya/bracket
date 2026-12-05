// Package imaging provides small, standard-library-only helpers for reading
// image metadata and producing thumbnails. It is intentionally separate from
// github.com/Toolifya/bracket/http so applications that never handle images do not pay for the
// decoders.
package imaging

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"

	_ "image/gif" // register GIF decoder
)

// DefaultJPEGQuality is used by ThumbnailJPEG when quality is zero.
const DefaultJPEGQuality = 85

// ErrInvalidSize is returned when a thumbnail bound is not positive.
var ErrInvalidSize = errors.New("imaging: thumbnail size must be positive")

// ErrInvalidQuality is returned when JPEG quality is negative or above 100.
var ErrInvalidQuality = errors.New("imaging: JPEG quality must be between 0 and 100")

// ErrUnsupportedFormat is returned when the input is not a supported image.
var ErrUnsupportedFormat = errors.New("imaging: unsupported or invalid image")

// ErrImageTooLarge is returned when the decoded dimensions exceed the safety
// limit.
var ErrImageTooLarge = errors.New("imaging: image dimensions are too large")

// ErrImageDataTooLarge is returned when a non-seekable input exceeds
// DefaultMaxImageBytes and must be buffered before decoding.
var ErrImageDataTooLarge = errors.New("imaging: encoded image is too large")

// DefaultMaxImageBytes bounds the encoded input buffered when the reader is not
// an io.ReadSeeker (20 MiB).
const DefaultMaxImageBytes int64 = 20 << 20

// maxPixels bounds decoded image dimensions to avoid decompression bombs.
const maxPixels = 50_000_000

// Info describes an encoded image.
type Info struct {
	Width  int
	Height int
	Format string
}

// Detect reads only the image header and reports its dimensions and format.
func Detect(r io.Reader) (Info, error) {
	if r == nil {
		return Info{}, ErrUnsupportedFormat
	}
	config, format, err := image.DecodeConfig(r)
	if err != nil {
		return Info{}, fmt.Errorf("%w: %v", ErrUnsupportedFormat, err)
	}
	if config.Width <= 0 || config.Height <= 0 {
		return Info{}, ErrUnsupportedFormat
	}
	return Info{Width: config.Width, Height: config.Height, Format: format}, nil
}

// Thumbnail decodes r, scales it down to fit within maxWidth by maxHeight while
// preserving the aspect ratio, and returns a PNG. Images already within bounds
// are re-encoded without scaling. Non-positive bounds return ErrInvalidSize.
func Thumbnail(r io.Reader, maxWidth, maxHeight int) ([]byte, error) {
	output, err := thumbnailImage(r, maxWidth, maxHeight)
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, output); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

// ThumbnailJPEG is Thumbnail with JPEG output. quality is between 1 and 100;
// zero uses DefaultJPEGQuality. Transparent pixels are composited onto white
// because JPEG has no alpha channel. Non-positive bounds return ErrInvalidSize
// and quality outside 0-100 returns ErrInvalidQuality.
func ThumbnailJPEG(r io.Reader, maxWidth, maxHeight, quality int) ([]byte, error) {
	if quality < 0 || quality > 100 {
		return nil, ErrInvalidQuality
	}
	if quality == 0 {
		quality = DefaultJPEGQuality
	}
	output, err := thumbnailImage(r, maxWidth, maxHeight)
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, flatten(output), &jpeg.Options{Quality: quality}); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}

func thumbnailImage(r io.Reader, maxWidth, maxHeight int) (image.Image, error) {
	if maxWidth <= 0 || maxHeight <= 0 {
		return nil, ErrInvalidSize
	}
	if r == nil {
		return nil, ErrUnsupportedFormat
	}

	// Validate the declared dimensions from the header before decoding. A
	// small PNG can claim enormous dimensions, and image.Decode would allocate
	// the full pixel buffer before a post-decode check ran.
	seeker, err := imageSeeker(r)
	if err != nil {
		return nil, err
	}
	config, _, err := image.DecodeConfig(seeker)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupportedFormat, err)
	}
	if config.Width <= 0 || config.Height <= 0 {
		return nil, ErrUnsupportedFormat
	}
	if int64(config.Width)*int64(config.Height) > maxPixels {
		return nil, ErrImageTooLarge
	}
	if _, err := seeker.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupportedFormat, err)
	}
	source, _, err := image.Decode(seeker)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrUnsupportedFormat, err)
	}
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, ErrUnsupportedFormat
	}
	if int64(width)*int64(height) > maxPixels {
		return nil, ErrImageTooLarge
	}

	targetWidth, targetHeight := fit(width, height, maxWidth, maxHeight)
	if targetWidth == width && targetHeight == height {
		return source, nil
	}
	return scale(source, targetWidth, targetHeight), nil
}

// imageSeeker reuses a seekable reader or buffers a bounded, non-seekable
// input so DecodeConfig and Decode can read the same bytes twice.
func imageSeeker(r io.Reader) (io.ReadSeeker, error) {
	if seeker, ok := r.(io.ReadSeeker); ok {
		return seeker, nil
	}
	data, err := io.ReadAll(io.LimitReader(r, DefaultMaxImageBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > DefaultMaxImageBytes {
		return nil, ErrImageDataTooLarge
	}
	return bytes.NewReader(data), nil
}

// flatten composites images with transparency onto white so JPEG encoding does
// not turn transparent pixels black.
func flatten(source image.Image) image.Image {
	if opaque, ok := source.(interface{ Opaque() bool }); ok && opaque.Opaque() {
		return source
	}
	bounds := source.Bounds()
	target := image.NewRGBA(image.Rect(0, 0, bounds.Dx(), bounds.Dy()))
	draw.Draw(target, target.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	draw.Draw(target, target.Bounds(), source, bounds.Min, draw.Over)
	return target
}

func fit(width, height, maxWidth, maxHeight int) (int, int) {
	if width <= maxWidth && height <= maxHeight {
		return width, height
	}
	ratio := math.Min(float64(maxWidth)/float64(width), float64(maxHeight)/float64(height))
	targetWidth := int(math.Round(float64(width) * ratio))
	targetHeight := int(math.Round(float64(height) * ratio))
	if targetWidth < 1 {
		targetWidth = 1
	}
	if targetHeight < 1 {
		targetHeight = 1
	}
	return targetWidth, targetHeight
}

// scale resizes source into a new RGBA image using bilinear sampling.
func scale(source image.Image, width, height int) *image.RGBA {
	bounds := source.Bounds()
	sourceWidth, sourceHeight := bounds.Dx(), bounds.Dy()
	target := image.NewRGBA(image.Rect(0, 0, width, height))
	if sourceWidth == 0 || sourceHeight == 0 {
		return target
	}
	sample := samplerFor(source)
	scaleX := float64(sourceWidth) / float64(width)
	scaleY := float64(sourceHeight) / float64(height)

	for y := 0; y < height; y++ {
		sourceY := (float64(y)+0.5)*scaleY - 0.5
		y0 := int(math.Floor(sourceY))
		if y0 < 0 {
			y0 = 0
		}
		y1 := y0 + 1
		if y1 >= sourceHeight {
			y1 = sourceHeight - 1
		}
		fy := sourceY - float64(y0)
		if fy < 0 {
			fy = 0
		}

		for x := 0; x < width; x++ {
			sourceX := (float64(x)+0.5)*scaleX - 0.5
			x0 := int(math.Floor(sourceX))
			if x0 < 0 {
				x0 = 0
			}
			x1 := x0 + 1
			if x1 >= sourceWidth {
				x1 = sourceWidth - 1
			}
			fx := sourceX - float64(x0)
			if fx < 0 {
				fx = 0
			}

			r00, g00, b00, a00 := sample(bounds.Min.X+x0, bounds.Min.Y+y0)
			r10, g10, b10, a10 := sample(bounds.Min.X+x1, bounds.Min.Y+y0)
			r01, g01, b01, a01 := sample(bounds.Min.X+x0, bounds.Min.Y+y1)
			r11, g11, b11, a11 := sample(bounds.Min.X+x1, bounds.Min.Y+y1)

			offset := target.PixOffset(x, y)
			target.Pix[offset+0] = uint8(bilinear(r00, r10, r01, r11, fx, fy) >> 8)
			target.Pix[offset+1] = uint8(bilinear(g00, g10, g01, g11, fx, fy) >> 8)
			target.Pix[offset+2] = uint8(bilinear(b00, b10, b01, b11, fx, fy) >> 8)
			target.Pix[offset+3] = uint8(bilinear(a00, a10, a01, a11, fx, fy) >> 8)
		}
	}
	return target
}

// pixelSampler returns premultiplied RGBA values for one pixel.
type pixelSampler func(x, y int) (r, g, b, a uint32)

// samplerFor selects a concrete accessor so the hot loop does not box a
// color.Color interface on every sample.
func samplerFor(source image.Image) pixelSampler {
	switch typed := source.(type) {
	case *image.RGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.RGBAAt(x, y)
			return c.RGBA()
		}
	case *image.NRGBA:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.NRGBAAt(x, y)
			return c.RGBA()
		}
	case *image.RGBA64:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.RGBA64At(x, y)
			return c.RGBA()
		}
	case *image.NRGBA64:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.NRGBA64At(x, y)
			return c.RGBA()
		}
	case *image.Gray:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.GrayAt(x, y)
			return c.RGBA()
		}
	case *image.Gray16:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.Gray16At(x, y)
			return c.RGBA()
		}
	case *image.YCbCr:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.YCbCrAt(x, y)
			return c.RGBA()
		}
	case *image.Paletted:
		return func(x, y int) (uint32, uint32, uint32, uint32) {
			c := typed.Palette[typed.ColorIndexAt(x, y)]
			return c.RGBA()
		}
	}
	return func(x, y int) (uint32, uint32, uint32, uint32) {
		return source.At(x, y).RGBA()
	}
}

func bilinear(v00, v10, v01, v11 uint32, fx, fy float64) uint32 {
	top := float64(v00)*(1-fx) + float64(v10)*fx
	bottom := float64(v01)*(1-fx) + float64(v11)*fx
	return uint32(top*(1-fy) + bottom*fy)
}
