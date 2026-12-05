package http

import (
	"bytes"
	"errors"
	"io"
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

func TestFormFilesStreamMultiple(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "a.txt", "alpha")
		writeFile(t, writer, "other", "skip.txt", "skip")
		writeFile(t, writer, "docs", "b.txt", "beta")
	})

	buffers := map[string]*bytes.Buffer{}
	files, err := ctx.FormFilesStream("docs", 0, func(info FileStream) (io.Writer, error) {
		buf := &bytes.Buffer{}
		buffers[info.Filename] = buf
		return buf, nil
	})
	if err != nil {
		t.Fatalf("FormFilesStream: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("files = %d, want 2", len(files))
	}
	if files[0].Field != "docs" || files[0].Filename != "a.txt" || files[0].Size != 5 {
		t.Fatalf("first = %+v", files[0])
	}
	if files[0].ContentType != "application/octet-stream" {
		t.Fatalf("content type = %q", files[0].ContentType)
	}
	if buffers["a.txt"].String() != "alpha" {
		t.Fatalf("a.txt = %q", buffers["a.txt"].String())
	}
	if files[1].Filename != "b.txt" || files[1].Size != 4 || buffers["b.txt"].String() != "beta" {
		t.Fatalf("second = %+v body = %q", files[1], buffers["b.txt"].String())
	}
	if _, ok := buffers["skip.txt"]; ok {
		t.Fatal("streamed a file from a different field")
	}
}

func TestFormFilesStreamSanitizesFilename(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "../../etc/passwd", "secret")
	})

	var name string
	files, err := ctx.FormFilesStream("docs", 0, func(info FileStream) (io.Writer, error) {
		name = info.Filename
		return &bytes.Buffer{}, nil
	})
	if err != nil {
		t.Fatalf("FormFilesStream: %v", err)
	}
	if len(files) != 1 || name != "passwd" || files[0].Filename != "passwd" {
		t.Fatalf("files = %+v, name = %q", files, name)
	}
}

func TestFormFilesStreamLimit(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "small.txt", "alpha")
		writeFile(t, writer, "docs", "big.bin", strings.Repeat("x", 4096))
	})

	var created []string
	files, err := ctx.FormFilesStream("docs", 64, func(info FileStream) (io.Writer, error) {
		created = append(created, info.Filename)
		return &bytes.Buffer{}, nil
	})
	if !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("err = %v, want ErrBodyTooLarge", err)
	}
	if len(files) != 1 || files[0].Filename != "small.txt" || files[0].Size != 5 {
		t.Fatalf("files = %+v", files)
	}
	if len(created) != 2 || created[0] != "small.txt" || created[1] != "big.bin" {
		t.Fatalf("created = %v", created)
	}
}

func TestFormFilesStreamAbsent(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		_ = writer.WriteField("name", "ada")
	})
	files, err := ctx.FormFilesStream("missing", 0, func(FileStream) (io.Writer, error) {
		return &bytes.Buffer{}, nil
	})
	if err != nil || files != nil {
		t.Fatalf("files = %+v, err = %v", files, err)
	}
}

func TestFormFilesStreamNonMultipart(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", "name=ada")
	ctx.Request.Header.Set("Content-Type", formContentType)

	files, err := ctx.FormFilesStream("avatar", 0, func(FileStream) (io.Writer, error) {
		return &bytes.Buffer{}, nil
	})
	if err != nil || files != nil {
		t.Fatalf("files = %+v, err = %v", files, err)
	}
}

func TestFormFilesStreamNilArgs(t *testing.T) {
	create := func(FileStream) (io.Writer, error) { return &bytes.Buffer{}, nil }

	var nilCtx *Context
	if _, err := nilCtx.FormFilesStream("a", 0, create); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context err = %v", err)
	}

	noRequest := NewContext(nil, nil)
	if _, err := noRequest.FormFilesStream("a", 0, create); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("nil request err = %v", err)
	}

	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "a.txt", "alpha")
	})
	if _, err := ctx.FormFilesStream("docs", 0, nil); !errors.Is(err, ErrNilWriter) {
		t.Fatalf("nil create err = %v", err)
	}
}

func TestFormFilesStreamNilWriter(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "a.txt", "alpha")
	})
	if _, err := ctx.FormFilesStream("docs", 0, func(FileStream) (io.Writer, error) {
		return nil, nil
	}); !errors.Is(err, ErrNilWriter) {
		t.Fatalf("err = %v, want ErrNilWriter", err)
	}
}

func TestFormFilesStreamCreateError(t *testing.T) {
	sentinel := errors.New("boom")
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "a.txt", "alpha")
	})
	files, err := ctx.FormFilesStream("docs", 0, func(FileStream) (io.Writer, error) {
		return nil, sentinel
	})
	if !errors.Is(err, sentinel) || files != nil {
		t.Fatalf("files = %+v, err = %v", files, err)
	}
}

func TestFormFilesStreamMalformed(t *testing.T) {
	ctx, _ := newTestContext(MethodPost, "/", "not really multipart")
	ctx.Request.Header.Set("Content-Type", "multipart/form-data; boundary=xyz")

	_, err := ctx.FormFilesStream("avatar", 0, func(FileStream) (io.Writer, error) {
		return &bytes.Buffer{}, nil
	})
	if err == nil {
		t.Fatal("expected malformed multipart error")
	}
	if got := AsError(err); got.Status != StatusBadRequest {
		t.Fatalf("status = %d, err = %v", got.Status, err)
	}
}

func TestFormFilesStreamParsedFallback(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "a.txt", "alpha")
		writeFile(t, writer, "docs", "b.txt", "beta")
	})
	if _, err := ctx.MultipartForm(); err != nil {
		t.Fatalf("MultipartForm: %v", err)
	}

	buffers := map[string]*bytes.Buffer{}
	files, err := ctx.FormFilesStream("docs", 0, func(info FileStream) (io.Writer, error) {
		buf := &bytes.Buffer{}
		buffers[info.Filename] = buf
		return buf, nil
	})
	if err != nil {
		t.Fatalf("FormFilesStream: %v", err)
	}
	if len(files) != 2 || buffers["a.txt"].String() != "alpha" || buffers["b.txt"].String() != "beta" {
		t.Fatalf("files = %+v", files)
	}

	if _, err := ctx.FormFilesStream("docs", 2, func(FileStream) (io.Writer, error) {
		return &bytes.Buffer{}, nil
	}); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("parsed limit err = %v, want ErrBodyTooLarge", err)
	}
}

type closeTrackingWriter struct {
	bytes.Buffer
	closed bool
}

func (w *closeTrackingWriter) Close() error {
	w.closed = true
	return nil
}

func TestFormFilesStreamClosesWriters(t *testing.T) {
	ctx, _ := multipartContext(t, MethodPost, "/", func(writer *multipart.Writer) {
		writeFile(t, writer, "docs", "a.txt", "alpha")
		writeFile(t, writer, "docs", "b.txt", "beta")
	})

	var writers []*closeTrackingWriter
	if _, err := ctx.FormFilesStream("docs", 0, func(FileStream) (io.Writer, error) {
		w := &closeTrackingWriter{}
		writers = append(writers, w)
		return w, nil
	}); err != nil {
		t.Fatalf("FormFilesStream: %v", err)
	}
	if len(writers) != 2 || !writers[0].closed || !writers[1].closed {
		t.Fatalf("writers not closed: %+v", writers)
	}
}
