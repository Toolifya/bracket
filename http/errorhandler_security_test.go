package http

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestDefaultErrorHandlerMasks5xx(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx := NewContext(recorder, httptest.NewRequest(MethodGet, "/", nil))
	DefaultErrorHandler(ctx, Internal("db: secret"))
	if recorder.Code != StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, StatusInternalServerError)
	}
	if strings.Contains(recorder.Body.String(), "db: secret") {
		t.Fatalf("body leaked detail: %s", recorder.Body.String())
	}
}

func TestDefaultErrorHandlerKeeps4xxMessage(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx := NewContext(recorder, httptest.NewRequest(MethodGet, "/", nil))
	DefaultErrorHandler(ctx, BadRequest("bad input"))
	if !strings.Contains(recorder.Body.String(), "bad input") {
		t.Fatalf("body = %s", recorder.Body.String())
	}
}
