package main

import (
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/tracing"
)

func TestExampleTracing(t *testing.T) {
	kernel := http.NewKernel(testRouter())
	kernel.Use(tracing.Middleware())

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	traceID := recorder.Header().Get(tracing.DefaultResponseHeader)
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(traceID) {
		t.Fatalf("trace id = %q", traceID)
	}

	const parent = "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01"
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header.Set(tracing.TraceparentHeader, parent)
	recorder = httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	if got := recorder.Header().Get(tracing.DefaultResponseHeader); got != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("continued trace id = %q", got)
	}
}
