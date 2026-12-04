package http

import (
	"net/http/httptest"
	"testing"
)

func BenchmarkKernelStaticJSON(b *testing.B) {
	kernel := NewKernel(NewRouter())
	kernel.Router().Get("/health", func(c *Context) error {
		return c.JSON(StatusOK, map[string]string{"status": "ok"})
	})
	request := httptest.NewRequest(MethodGet, "/health", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, request)
		if recorder.Code != StatusOK {
			b.Fatalf("status = %d", recorder.Code)
		}
	}
}

func BenchmarkRouterMatchStatic(b *testing.B) {
	router := NewRouter()
	router.Get("/health", func(*Context) error { return nil })
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if route, _, _ := router.match(MethodGet, "/health"); route == nil {
			b.Fatal("route did not match")
		}
	}
}

func BenchmarkRouterMatchParam(b *testing.B) {
	router := NewRouter()
	router.Get("/users/{id}", func(*Context) error { return nil })
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if route, values, _ := router.match(MethodGet, "/users/42"); route == nil || len(values) != 1 || values[0] != "42" {
			b.Fatal("route did not match")
		}
	}
}

func BenchmarkRouterMatchCatchAll(b *testing.B) {
	router := NewRouter()
	router.Get("/files/{path...}", func(*Context) error { return nil })
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if route, values, _ := router.match(MethodGet, "/files/assets/css/site.css"); route == nil || len(values) != 1 || values[0] != "assets/css/site.css" {
			b.Fatal("route did not match")
		}
	}
}
