package tracing

import (
	"net/http/httptest"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ok := Parse(validTraceparent); !ok {
			b.Fatal("parse failed")
		}
	}
}

func BenchmarkNew(b *testing.B) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := New(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMiddleware(b *testing.B) {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error { return c.String(http.StatusOK, "ok") })
	kernel := http.NewKernel(router)
	kernel.Use(Middleware())
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, request)
	}
}
