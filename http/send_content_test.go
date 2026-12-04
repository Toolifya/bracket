package http

import (
	"bytes"
	"errors"
	stdhttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestContextSendContent(t *testing.T) {
	modTime := time.Unix(1_700_000_000, 0)
	ctx, recorder := newTestContext(MethodGet, "/", "")
	if err := ctx.SendContent("hello.txt", modTime, bytes.NewReader([]byte("hello world"))); err != nil {
		t.Fatalf("SendContent: %v", err)
	}
	if recorder.Code != StatusOK || recorder.Body.String() != "hello world" {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Errorf("content type = %q", got)
	}
	if recorder.Header().Get("Last-Modified") == "" {
		t.Error("missing Last-Modified")
	}
}

func TestContextSendContentRange(t *testing.T) {
	ctx, recorder := newTestContext(MethodGet, "/", "")
	ctx.Request.Header.Set("Range", "bytes=0-4")
	if err := ctx.SendContent("data.bin", time.Unix(1, 0), bytes.NewReader([]byte("0123456789"))); err != nil {
		t.Fatalf("SendContent: %v", err)
	}
	if recorder.Code != StatusPartialContent || recorder.Body.String() != "01234" {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestContextSendContentHead(t *testing.T) {
	ctx, recorder := newTestContext(MethodHead, "/", "")
	if err := ctx.SendContent("body.txt", time.Now(), bytes.NewReader([]byte("body"))); err != nil {
		t.Fatalf("SendContent: %v", err)
	}
	if recorder.Code != StatusOK || recorder.Body.Len() != 0 {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestContextSendContentConditional(t *testing.T) {
	modTime := time.Unix(1_700_000_000, 0)
	ctx, recorder := newTestContext(MethodGet, "/", "")
	ctx.Request.Header.Set("If-Modified-Since", modTime.UTC().Format(stdhttp.TimeFormat))
	if err := ctx.SendContent("body.txt", modTime, bytes.NewReader([]byte("body"))); err != nil {
		t.Fatalf("SendContent: %v", err)
	}
	if recorder.Code != StatusNotModified {
		t.Fatalf("status = %d, want 304", recorder.Code)
	}
}

func TestContextSendContentNil(t *testing.T) {
	var nilContext *Context
	if err := nilContext.SendContent("a", time.Now(), bytes.NewReader(nil)); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context = %v", err)
	}
	missingRequest := NewContext(httptest.NewRecorder(), nil)
	if err := missingRequest.SendContent("a", time.Now(), bytes.NewReader(nil)); !errors.Is(err, ErrNilRequest) {
		t.Fatalf("nil request = %v", err)
	}
	ctx, _ := newTestContext(MethodGet, "/", "")
	if err := ctx.SendContent("a", time.Now(), nil); !errors.Is(err, ErrNilBody) {
		t.Fatalf("nil content = %v", err)
	}
}
