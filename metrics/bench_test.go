package metrics

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

func BenchmarkObserve(b *testing.B) {
	registry := New()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		registry.Observe("GET", "/users/{id}", 200, time.Millisecond)
	}
}

func BenchmarkMiddleware(b *testing.B) {
	registry := New()
	router := http.NewRouter()
	router.Get("/users/{id}", func(c *http.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	kernel := http.NewKernel(router)
	kernel.Use(registry.Middleware())
	request := httptest.NewRequest(http.MethodGet, "/users/42", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, request)
	}
}

func BenchmarkRender(b *testing.B) {
	registry := New()
	for i := 0; i < 100; i++ {
		registry.Observe("GET", "/users/{id}", 200, time.Millisecond)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if output := registry.render(); output == "" {
			b.Fatal("empty render")
		}
	}
}
