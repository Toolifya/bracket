package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestExampleMetrics(t *testing.T) {
	appMetrics.Reset()

	kernel := http.NewKernel(testRouter())
	kernel.Use(appMetrics.Middleware())
	kernel.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/health", nil))

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}

	body := recorder.Body.String()
	for _, want := range []string{
		"# TYPE http_requests_total counter",
		`http_requests_total{method="GET",route="/health",status="200"} 1`,
		"# TYPE http_request_duration_seconds histogram",
		"# TYPE http_active_requests gauge",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("body missing %q:\n%s", want, body)
		}
	}
}
