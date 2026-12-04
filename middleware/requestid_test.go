package middleware

import (
	"bytes"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestRequestIDGeneratesAndExposes(t *testing.T) {
	handler := RequestID()(func(c *http.Context) error {
		if RequestIDFrom(c) == "" {
			t.Error("RequestIDFrom returned empty")
		}
		return c.NoContent(http.StatusNoContent)
	})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	id := recorder.Header().Get(DefaultRequestIDHeader)
	if len(id) < minRequestIDLength {
		t.Fatalf("id = %q", id)
	}
	if got := RequestIDFrom(http.NewContext(recorder, request)); got != "" {
		t.Fatalf("fresh context id = %q", got)
	}
}

func TestRequestIDPreservesValidIncomingID(t *testing.T) {
	handler := RequestID()(func(c *http.Context) error {
		if got := RequestIDFrom(c); got != "proxy-request-42" {
			t.Errorf("id = %q", got)
		}
		return nil
	})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set(DefaultRequestIDHeader, "proxy-request-42")
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if got := recorder.Header().Get(DefaultRequestIDHeader); got != "proxy-request-42" {
		t.Fatalf("header = %q", got)
	}
}

func TestRequestIDReplacesInvalidIncomingID(t *testing.T) {
	handler := RequestIDWith(RequestIDConfig{Header: "X-Trace-ID"})(func(c *http.Context) error {
		if got := RequestIDFrom(c); got == "bad id" || got == "" {
			t.Errorf("id = %q", got)
		}
		return nil
	})
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("X-Trace-ID", "bad id")
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if got := recorder.Header().Get("X-Trace-ID"); got == "" || got == "bad id" {
		t.Fatalf("header = %q", got)
	}
}

func TestRequestIDRejectsMissingContext(t *testing.T) {
	err := RequestID()(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}

func TestRequestIDWithInvalidHeaderFallsBack(t *testing.T) {
	handler := RequestIDWith(RequestIDConfig{Header: "bad header"})(func(*http.Context) error { return nil })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if got := recorder.Header().Get(DefaultRequestIDHeader); got == "" {
		t.Fatal("default header was not set")
	}
}

func TestRequestIDIsUnique(t *testing.T) {
	seen := make(map[string]bool, 50)
	handler := RequestID()(func(c *http.Context) error {
		seen[RequestIDFrom(c)] = true
		return nil
	})
	for i := 0; i < 50; i++ {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		if err := handler(http.NewContext(recorder, request)); err != nil {
			t.Fatalf("handler: %v", err)
		}
	}
	if len(seen) != 50 {
		t.Fatalf("unique ids = %d, want 50", len(seen))
	}
}

func TestLoggerIncludesRequestID(t *testing.T) {
	var buffer bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buffer, nil))
	handler := RequestID()(LoggerWith(logger)(func(*http.Context) error { return nil }))
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/trace", nil)
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if !strings.Contains(buffer.String(), "request_id=") {
		t.Fatalf("log = %q", buffer.String())
	}
}
