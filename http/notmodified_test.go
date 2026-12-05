package http

import (
	"net/http/httptest"
	"testing"
)

func TestNotModified(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(MethodGet, "/", nil)
	request.Header.Set("If-None-Match", `W/"abc"`)
	ctx := NewContext(recorder, request)
	if !ctx.NotModified(`"abc"`) {
		t.Fatal("weak ETag should match")
	}
	if recorder.Code != StatusNotModified {
		t.Fatalf("status = %d, want %d", recorder.Code, StatusNotModified)
	}
	if got := recorder.Header().Get("ETag"); got != `"abc"` {
		t.Fatalf("ETag = %q", got)
	}
}

func TestNotModifiedWildcard(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(MethodGet, "/", nil)
	request.Header.Set("If-None-Match", "*")
	ctx := NewContext(recorder, request)
	if !ctx.NotModified(`"abc"`) {
		t.Fatal("wildcard should match")
	}
}

func TestNotModifiedMismatch(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(MethodGet, "/", nil)
	request.Header.Set("If-None-Match", `"other"`)
	ctx := NewContext(recorder, request)
	if ctx.NotModified(`"abc"`) {
		t.Fatal("different ETag should not match")
	}
	if recorder.Code != StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, StatusOK)
	}
}
