package http

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestContextBytes(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/", "")
	if err := ctx.Bytes(StatusCreated, "image/png", []byte{1, 2, 3}); err != nil {
		t.Fatalf("Bytes: %v", err)
	}
	if recorder.Code != StatusCreated {
		t.Errorf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "image/png" {
		t.Errorf("content type = %q", got)
	}
	if !bytes.Equal(recorder.Body.Bytes(), []byte{1, 2, 3}) {
		t.Errorf("body = %v", recorder.Body.Bytes())
	}

	ctx, recorder = newTestContext(MethodGet, "/", "")
	if err := ctx.Bytes(StatusOK, "", []byte("x")); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/octet-stream" {
		t.Errorf("default content type = %q", got)
	}
}

func TestContextStream(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/", "")
	if err := ctx.Stream(StatusOK, "text/plain", strings.NewReader("streamed")); err != nil {
		t.Fatalf("Stream: %v", err)
	}
	if recorder.Body.String() != "streamed" {
		t.Errorf("body = %q", recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/plain" {
		t.Errorf("content type = %q", got)
	}

	ctx, _ = newTestContext(MethodGet, "/", "")
	if err := ctx.Stream(StatusOK, "", nil); !errors.Is(err, ErrNilBody) {
		t.Errorf("nil source = %v", err)
	}
}

func TestContextDownload(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/", "")
	if err := ctx.Download("../evil\r\nX-Bad: 1.txt", []byte("data")); err != nil {
		t.Fatalf("Download: %v", err)
	}
	if recorder.Body.String() != "data" {
		t.Errorf("body = %q", recorder.Body.String())
	}
	disposition := recorder.Header().Get("Content-Disposition")
	if !strings.HasPrefix(disposition, "attachment;") {
		t.Errorf("disposition = %q", disposition)
	}
	if strings.ContainsAny(disposition, "\r\n") {
		t.Errorf("header injection: %q", disposition)
	}
	if !strings.Contains(disposition, `filename=".._evilX-Bad: 1.txt"`) {
		t.Errorf("sanitized name missing: %q", disposition)
	}
}

func TestContextResponseNilReceiver(t *testing.T) {
	var ctx *Context
	if err := ctx.Bytes(StatusOK, "", nil); !errors.Is(err, ErrNilContext) {
		t.Errorf("Bytes = %v", err)
	}
	if err := ctx.Stream(StatusOK, "", strings.NewReader("")); !errors.Is(err, ErrNilContext) {
		t.Errorf("Stream = %v", err)
	}
	if err := ctx.Download("a.txt", nil); !errors.Is(err, ErrNilContext) {
		t.Errorf("Download = %v", err)
	}
	if err := ctx.NoContent(StatusNoContent); !errors.Is(err, ErrNilContext) {
		t.Errorf("NoContent = %v", err)
	}
}
