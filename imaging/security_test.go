package imaging

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"
)

func hugePNGHeader() []byte {
	var buffer bytes.Buffer
	buffer.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:4], 100000)
	binary.BigEndian.PutUint32(ihdr[4:8], 100000)
	ihdr[8] = 8 // bit depth
	ihdr[9] = 6 // RGBA
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], 13)
	buffer.Write(length[:])
	chunkType := []byte("IHDR")
	buffer.Write(chunkType)
	buffer.Write(ihdr)
	crc := crc32.NewIEEE()
	crc.Write(chunkType)
	crc.Write(ihdr)
	var sum [4]byte
	binary.BigEndian.PutUint32(sum[:], crc.Sum32())
	buffer.Write(sum[:])
	return buffer.Bytes()
}

func TestThumbnailRejectsDecompressionBomb(t *testing.T) {
	header := bytes.NewReader(hugePNGHeader())
	if _, err := Thumbnail(header, 100, 100); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("Thumbnail error = %v, want ErrImageTooLarge", err)
	}
	if _, err := ThumbnailJPEG(bytes.NewReader(hugePNGHeader()), 100, 100, 0); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("ThumbnailJPEG error = %v, want ErrImageTooLarge", err)
	}
}

func TestThumbnailSmallImageStillWorks(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	source.Set(0, 0, color.NRGBA{R: 255, A: 255})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	output, err := Thumbnail(bytes.NewReader(encoded.Bytes()), 1, 1)
	if err != nil {
		t.Fatalf("Thumbnail: %v", err)
	}
	if len(output) == 0 {
		t.Fatal("empty output")
	}
}

type readerOnly struct{ io.Reader }

func TestThumbnailBuffersNonSeekableInput(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	output, err := Thumbnail(readerOnly{bytes.NewReader(encoded.Bytes())}, 1, 1)
	if err != nil {
		t.Fatalf("Thumbnail: %v", err)
	}
	if len(output) == 0 {
		t.Fatal("empty output")
	}
}
