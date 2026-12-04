package metrics

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

func render(t *testing.T, registry *Registry) string {
	t.Helper()
	recorder := httptest.NewRecorder()
	ctx := http.NewContext(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if err := registry.Handler()(ctx); err != nil {
		t.Fatalf("Handler: %v", err)
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/plain") {
		t.Fatalf("content type = %q", got)
	}
	return recorder.Body.String()
}

func TestRegistryObserveAndRender(t *testing.T) {
	registry := New()
	registry.Observe("GET", "/users/{id}", 200, 12*time.Millisecond)
	registry.Observe("GET", "/users/{id}", 500, 3*time.Second)

	output := render(t, registry)
	for _, want := range []string{
		"# TYPE http_requests_total counter",
		`http_requests_total{method="GET",route="/users/{id}",status="200"} 1`,
		`http_requests_total{method="GET",route="/users/{id}",status="500"} 1`,
		"# TYPE http_request_duration_seconds histogram",
		`http_request_duration_seconds_bucket{method="GET",route="/users/{id}",le="0.025"} 1`,
		`http_request_duration_seconds_bucket{method="GET",route="/users/{id}",le="0.01"} 0`,
		`http_request_duration_seconds_bucket{method="GET",route="/users/{id}",le="+Inf"} 2`,
		`http_request_duration_seconds_sum{method="GET",route="/users/{id}"} 3.012`,
		`http_request_duration_seconds_count{method="GET",route="/users/{id}"} 2`,
		"# TYPE http_active_requests gauge",
		"http_active_requests 0",
	} {
		if !strings.Contains(output, want) {
			t.Errorf("output missing %q:\n%s", want, output)
		}
	}
}

func TestMiddlewareRecordsMatchedRoute(t *testing.T) {
	registry := New()
	router := http.NewRouter()
	router.Get("/users/{id}", func(c *http.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	kernel := http.NewKernel(router)
	kernel.Use(registry.Middleware())

	kernel.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/users/42", nil))

	output := render(t, registry)
	if !strings.Contains(output, `http_requests_total{method="GET",route="/users/{id}",status="200"} 1`) {
		t.Fatalf("matched route missing:\n%s", output)
	}
	if strings.Contains(output, "route=\"/users/42\"") {
		t.Fatalf("raw path leaked into labels:\n%s", output)
	}
}

func TestMiddlewareRecordsUnmatched(t *testing.T) {
	registry := New()
	kernel := http.NewKernel(http.NewRouter())
	kernel.Use(registry.Middleware())

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/missing", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}

	output := render(t, registry)
	if !strings.Contains(output, `http_requests_total{method="GET",route="unmatched",status="404"} 1`) {
		t.Fatalf("unmatched label missing:\n%s", output)
	}
}

func TestNilRegistryMiddleware(t *testing.T) {
	var registry *Registry
	err := registry.Middleware()(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}

func TestReset(t *testing.T) {
	registry := New()
	registry.Observe("GET", "/", 200, time.Millisecond)
	registry.Reset()
	output := render(t, registry)
	if strings.Contains(output, "http_requests_total{") {
		t.Fatalf("metrics were not reset:\n%s", output)
	}
	if !strings.Contains(output, "http_active_requests 0") {
		t.Fatalf("gauge missing:\n%s", output)
	}
}

func TestConcurrentObserve(t *testing.T) {
	registry := New()
	var group sync.WaitGroup
	for index := 0; index < 100; index++ {
		group.Add(1)
		go func() {
			defer group.Done()
			registry.Observe("GET", "/", 200, time.Millisecond)
		}()
	}
	group.Wait()

	output := render(t, registry)
	if !strings.Contains(output, `http_requests_total{method="GET",route="/",status="200"} 100`) {
		t.Fatalf("count mismatch:\n%s", output)
	}
}

func TestLabelEscaping(t *testing.T) {
	registry := New()
	registry.Observe("GET", "/a\"b\\c\nd", 200, time.Millisecond)
	output := render(t, registry)
	if !strings.Contains(output, `route="/a\"b\\c\nd"`) {
		t.Fatalf("label escaping failed:\n%s", output)
	}
}
