package middleware

import (
	"bytes"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestLogger(t *testing.T) {
	var buffer bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buffer, nil))

	handler := LoggerWith(logger)(func(c *http.Context) error {
		return c.String(http.StatusCreated, "created")
	})
	request := httptest.NewRequest(http.MethodGet, "/users", nil)
	ctx := http.NewContext(httptest.NewRecorder(), request)
	if err := handler(ctx); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	logged := buffer.String()
	for _, want := range []string{"method=GET", "path=/users", "status=201", "msg=\"http request\""} {
		if !strings.Contains(logged, want) {
			t.Errorf("log %q does not contain %q", logged, want)
		}
	}
}

func TestLoggerLogsErrors(t *testing.T) {
	var buffer bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buffer, nil))

	handler := LoggerWith(logger)(func(*http.Context) error {
		return http.BadRequest("nope")
	})
	request := httptest.NewRequest(http.MethodPost, "/items", nil)
	ctx := http.NewContext(httptest.NewRecorder(), request)
	if err := handler(ctx); err == nil {
		t.Fatal("expected error")
	}

	if !strings.Contains(buffer.String(), "level=WARN") {
		t.Errorf("log = %q", buffer.String())
	}
	if !strings.Contains(buffer.String(), "status=400") {
		t.Errorf("log = %q", buffer.String())
	}
	if !strings.Contains(buffer.String(), "error=\"400 nope\"") {
		t.Errorf("log = %q", buffer.String())
	}
}
