package imaging

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func benchPNG(b *testing.B, size int) []byte {
	b.Helper()
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x), G: uint8(y), B: 120, A: 255})
		}
	}
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, img); err != nil {
		b.Fatal(err)
	}
	return buffer.Bytes()
}

func BenchmarkDetect(b *testing.B) {
	data := benchPNG(b, 256)
	reader := bytes.NewReader(data)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := reader.Seek(0, 0); err != nil {
			b.Fatal(err)
		}
		if _, err := Detect(reader); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkThumbnail(b *testing.B) {
	data := benchPNG(b, 512)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Thumbnail(bytes.NewReader(data), 128, 128); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkThumbnailJPEG(b *testing.B) {
	data := benchPNG(b, 512)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := ThumbnailJPEG(bytes.NewReader(data), 128, 128, DefaultJPEGQuality); err != nil {
			b.Fatal(err)
		}
	}
}
