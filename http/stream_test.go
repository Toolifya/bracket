package http

import (
	"bytes"
	"errors"
	"mime/multipart"
	"strings"
	"testing"
)

func TestFormFileStreamStreams(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		_ = writer.WriteField("name", "ada")
		writeFile(t, writer, "avatar", "avatar.png", "hello world")
	})

	var dst bytes.Buffer
	info, err := ctx.FormFileStream("avatar", 0, &dst)
	if err != nil {
		t.Fatalf("FormFileStream: %v", err)
	}
	if info.Field != "avatar" || info.Filename != "avatar.png" {
		t.Fatalf("info = %+v", info)
	}
	if info.ContentType != "application/octet-stream" {
		t.Fatalf("content type = %q", info.ContentType)
	}
	if info.Size != int64(len("hello world")) || dst.String() != "hello world" {
		t.Fatalf("size = %d, body = %q", info.Size, dst.String())
	}
	// Streaming consumes the body through multipart.Reader, so the file is not
	// cached on the request and a later lookup cannot re-read it.
	if _, err := ctx.FormFile("avatar"); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("FormFile after stream = %v, want ErrFileNotFound", err)
	}
}

func TestFormFileStreamDeclaredContentType(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		header := make(map[string][]string)
		header["Content-Disposition"] = []string{`form-data; name="notes"; filename="notes.txt"`}
		header["Content-Type"] = []string{"text/plain; charset=utf-8"}
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write([]byte("hi")); err != nil {
			t.Fatal(err)
		}
	})

	var dst bytes.Buffer
	info, err := ctx.FormFileStream("notes", 0, &dst)
	if err != nil {
		t.Fatalf("FormFileStream: %v", err)
	}
	if info.ContentType != "text/plain; charset=utf-8" {
		t.Fatalf("content type = %q", info.ContentType)
	}
	if dst.String() != "hi" {
		t.Fatalf("body = %q", dst.String())
	}
}

func TestFormFileStreamSanitizesFilename(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "avatar", "../../etc/passwd", "secret")
	})

	var dst bytes.Buffer
	info, err := ctx.FormFileStream("avatar", 0, &dst)
	if err != nil {
		t.Fatalf("FormFileStream: %v", err)
	}
	if info.Filename != "passwd" {
		t.Fatalf("filename = %q, want passwd", info.Filename)
	}
}

func TestFormFileStreamMissing(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		_ = writer.WriteField("name", "ada")
	})

	if _, err := ctx.FormFileStream("missing", 0, &bytes.Buffer{}); !errors.Is(err, ErrFileNotFound) {
		t.Fatalf("err = %v, want ErrFileNotFound", err)
	}
	if got := AsError(ErrFileNotFound); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, want %d", got.Status, StatusBadRequest)
	}
}

func TestFormFileStreamLimit(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "avatar", "big.bin", strings.Repeat("x", 4096))
	})

	var dst bytes.Buffer
	info, err := ctx.FormFileStream("avatar", 128, &dst)
	if !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("err = %v, want ErrBodyTooLarge", err)
	}
	if info != (FileStream{}) {
		t.Fatalf("info = %+v, want zero value on error", info)
	}
	if dst.Len() > 128 {
		t.Fatalf("wrote %d bytes, want at most 128", dst.Len())
	}
	if got := AsError(ErrBodyTooLarge); got.Status != StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", got.Status, StatusRequestEntityTooLarge)
	}
}

func TestFormFileStreamUnsupportedContentType(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", "name=ada")
	ctx.Request.Header.Set("Content-Type", formContentType)

	if _, err := ctx.FormFileStream("avatar", 0, &bytes.Buffer{}); !errors.Is(err, ErrUnsupportedFormContentType) {
		t.Fatalf("err = %v, want ErrUnsupportedFormContentType", err)
	}
}

func TestFormFileStreamMalformed(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", "not really multipart")
	ctx.Request.Header.Set("Content-Type", "multipart/form-data; boundary=xyz")

	_, err := ctx.FormFileStream("avatar", 0, &bytes.Buffer{})
	if err == nil {
		t.Fatal("expected malformed multipart error")
	}
	if got := AsError(err); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, err = %v", got.Status, err)
	}
}

func TestFormFileStreamNilArgs(t *testing.T) {
	var nilCtx *Context
	if _, err := nilCtx.FormFileStream("a", 0, &bytes.Buffer{}); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context err = %v", err)
	}

	noRequest := NewContext(nil, nil)
	if _, err := noRequest.FormFileStream("a", 0, &bytes.Buffer{}); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("nil request err = %v", err)
	}

	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "avatar", "a.png", "x")
	})
	if _, err := ctx.FormFileStream("avatar", 0, nil); !errors.Is(err, ErrNilWriter) {
		t.Fatalf("nil writer err = %v", err)
	}
}

func TestFormFileStreamParsedFallback(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "avatar", "a.png", "payload")
	})
	if _, err := ctx.MultipartForm(); err != nil {
		t.Fatalf("MultipartForm: %v", err)
	}

	var dst bytes.Buffer
	info, err := ctx.FormFileStream("avatar", 0, &dst)
	if err != nil {
		t.Fatalf("FormFileStream: %v", err)
	}
	if info.Filename != "a.png" || info.Size != int64(len("payload")) || dst.String() != "payload" {
		t.Fatalf("info = %+v, body = %q", info, dst.String())
	}

	if _, err := ctx.FormFileStream("avatar", 2, &bytes.Buffer{}); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("parsed limit err = %v, want ErrBodyTooLarge", err)
	}
}
