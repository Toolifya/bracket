package storage

import (
	"context"
	"errors"
	"io"
	"io/fs"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestLocalStatAndOpenSeeker(t *testing.T) {
	ctx := context.Background()
	disk, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()

	if err := disk.Put(ctx, "media/clip.bin", []byte("0123456789")); err != nil {
		t.Fatal(err)
	}

	info, err := disk.Stat(ctx, "media/clip.bin")
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if info.Size() != 10 || info.IsDir() {
		t.Fatalf("info = %v", info)
	}

	file, err := disk.OpenSeeker(ctx, "media/clip.bin")
	if err != nil {
		t.Fatalf("OpenSeeker: %v", err)
	}
	defer file.Close()

	if _, err := file.Seek(4, io.SeekStart); err != nil {
		t.Fatalf("Seek: %v", err)
	}
	buffer := make([]byte, 3)
	if _, err := io.ReadFull(file, buffer); err != nil {
		t.Fatalf("ReadFull: %v", err)
	}
	if string(buffer) != "456" {
		t.Fatalf("read = %q", buffer)
	}
}

func TestLocalStatAndSeekerErrors(t *testing.T) {
	ctx := context.Background()
	disk, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()

	if _, err := disk.Stat(ctx, "../x"); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("stat invalid path = %v", err)
	}
	if _, err := disk.OpenSeeker(ctx, "../x"); !errors.Is(err, ErrInvalidPath) {
		t.Fatalf("open invalid path = %v", err)
	}
	if _, err := disk.Stat(ctx, "missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("stat missing = %v", err)
	}
	if _, err := disk.OpenSeeker(ctx, "missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("open missing = %v", err)
	}

	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := disk.Stat(cancelled, "missing"); !errors.Is(err, context.Canceled) {
		t.Fatalf("stat cancelled = %v", err)
	}
	if _, err := disk.OpenSeeker(cancelled, "missing"); !errors.Is(err, context.Canceled) {
		t.Fatalf("open cancelled = %v", err)
	}

	var nilDisk *Local
	if _, err := nilDisk.Stat(ctx, "x"); !errors.Is(err, ErrNilDisk) {
		t.Fatalf("nil disk stat = %v", err)
	}
	if _, err := nilDisk.OpenSeeker(ctx, "x"); !errors.Is(err, ErrNilDisk) {
		t.Fatalf("nil disk open = %v", err)
	}
}

func TestOpenSeekerServesRange(t *testing.T) {
	ctx := context.Background()
	disk, err := NewLocal(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer disk.Close()
	if err := disk.Put(ctx, "clip.mp4", []byte("0123456789")); err != nil {
		t.Fatal(err)
	}

	router := http.NewRouter()
	router.Get("/media/{path...}", func(c *http.Context) error {
		name := c.Param("path")
		info, err := disk.Stat(ctx, name)
		if err != nil {
			return http.NotFound("")
		}
		file, err := disk.OpenSeeker(ctx, name)
		if err != nil {
			return http.NotFound("")
		}
		defer file.Close()
		return c.SendContent(name, info.ModTime(), file)
	})
	kernel := http.NewKernel(router)

	request := httptest.NewRequest(stdhttp.MethodGet, "/media/clip.mp4", nil)
	request.Header.Set("Range", "bytes=2-4")
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusPartialContent {
		t.Fatalf("status = %d", recorder.Code)
	}
	if recorder.Body.String() != "234" {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}
