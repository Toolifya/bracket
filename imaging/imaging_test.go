package imaging

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func samplePNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x % 256), G: uint8(y % 256), B: 128, A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestDetect(t *testing.T) {
	info, err := Detect(bytes.NewReader(samplePNG(t, 120, 80)))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if info.Width != 120 || info.Height != 80 || info.Format != "png" {
		t.Fatalf("info = %+v", info)
	}
}

func TestDetectJPEG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 10, 6))
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, img, nil); err != nil {
		t.Fatal(err)
	}
	info, err := Detect(bytes.NewReader(buffer.Bytes()))
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if info.Width != 10 || info.Height != 6 || info.Format != "jpeg" {
		t.Fatalf("info = %+v", info)
	}
}

func TestDetectInvalid(t *testing.T) {
	if _, err := Detect(bytes.NewReader([]byte("not an image"))); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("err = %v, want ErrUnsupportedFormat", err)
	}
	if _, err := Detect(nil); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("nil err = %v", err)
	}
}

func TestThumbnail(t *testing.T) {
	output, err := Thumbnail(bytes.NewReader(samplePNG(t, 200, 100)), 50, 50)
	if err != nil {
		t.Fatalf("Thumbnail: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(output))
	if err != nil {
		t.Fatalf("decode thumbnail: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 50 || bounds.Dy() != 25 {
		t.Fatalf("size = %dx%d, want 50x25", bounds.Dx(), bounds.Dy())
	}
}

func TestThumbnailTall(t *testing.T) {
	output, err := Thumbnail(bytes.NewReader(samplePNG(t, 50, 200)), 40, 40)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(output))
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 10 || bounds.Dy() != 40 {
		t.Fatalf("size = %dx%d, want 10x40", bounds.Dx(), bounds.Dy())
	}
}

func TestThumbnailKeepsSmallImage(t *testing.T) {
	output, err := Thumbnail(bytes.NewReader(samplePNG(t, 40, 20)), 100, 100)
	if err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(bytes.NewReader(output))
	if err != nil {
		t.Fatal(err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 40 || bounds.Dy() != 20 {
		t.Fatalf("size = %dx%d, want 40x20", bounds.Dx(), bounds.Dy())
	}
}

func TestThumbnailErrors(t *testing.T) {
	if _, err := Thumbnail(bytes.NewReader(samplePNG(t, 10, 10)), 0, 10); !errors.Is(err, ErrInvalidSize) {
		t.Fatalf("err = %v, want ErrInvalidSize", err)
	}
	if _, err := Thumbnail(bytes.NewReader([]byte("not an image")), 10, 10); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("err = %v, want ErrUnsupportedFormat", err)
	}
}

func transparentPNG(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(width/2, height/2, color.RGBA{R: 255, A: 255})
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func TestThumbnailJPEG(t *testing.T) {
	output, err := ThumbnailJPEG(bytes.NewReader(samplePNG(t, 200, 100)), 50, 50, 80)
	if err != nil {
		t.Fatalf("ThumbnailJPEG: %v", err)
	}
	img, err := jpeg.Decode(bytes.NewReader(output))
	if err != nil {
		t.Fatalf("decode thumbnail: %v", err)
	}
	bounds := img.Bounds()
	if bounds.Dx() != 50 || bounds.Dy() != 25 {
		t.Fatalf("size = %dx%d, want 50x25", bounds.Dx(), bounds.Dy())
	}
}

func TestThumbnailJPEGDefaultQuality(t *testing.T) {
	output, err := ThumbnailJPEG(bytes.NewReader(samplePNG(t, 40, 20)), 40, 20, 0)
	if err != nil {
		t.Fatalf("ThumbnailJPEG: %v", err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(output)); err != nil {
		t.Fatalf("decode thumbnail: %v", err)
	}
}

func TestThumbnailJPEGFlattensTransparency(t *testing.T) {
	output, err := ThumbnailJPEG(bytes.NewReader(transparentPNG(t, 20, 20)), 20, 20, 90)
	if err != nil {
		t.Fatalf("ThumbnailJPEG: %v", err)
	}
	img, err := jpeg.Decode(bytes.NewReader(output))
	if err != nil {
		t.Fatalf("decode thumbnail: %v", err)
	}
	r, g, b, _ := img.At(0, 0).RGBA()
	if r < 60000 || g < 60000 || b < 60000 {
		t.Fatalf("transparent corner = (%d,%d,%d), want white", r, g, b)
	}
}

func TestThumbnailJPEGErrors(t *testing.T) {
	if _, err := ThumbnailJPEG(bytes.NewReader(samplePNG(t, 10, 10)), 10, 10, -1); !errors.Is(err, ErrInvalidQuality) {
		t.Fatalf("negative quality = %v, want ErrInvalidQuality", err)
	}
	if _, err := ThumbnailJPEG(bytes.NewReader(samplePNG(t, 10, 10)), 10, 10, 101); !errors.Is(err, ErrInvalidQuality) {
		t.Fatalf("high quality = %v, want ErrInvalidQuality", err)
	}
	if _, err := ThumbnailJPEG(bytes.NewReader(samplePNG(t, 10, 10)), 0, 10, 80); !errors.Is(err, ErrInvalidSize) {
		t.Fatalf("invalid size = %v, want ErrInvalidSize", err)
	}
	if _, err := ThumbnailJPEG(nil, 10, 10, 80); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("nil reader = %v, want ErrUnsupportedFormat", err)
	}
	if _, err := ThumbnailJPEG(bytes.NewReader([]byte("not an image")), 10, 10, 80); !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("invalid image = %v, want ErrUnsupportedFormat", err)
	}
}
