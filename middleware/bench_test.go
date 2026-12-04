package middleware

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

func BenchmarkRateLimiterAllow(b *testing.B) {
	limiter, err := NewRateLimiter(RateLimitConfig{Limit: int(^uint(0) >> 1), Window: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if allowed, _, _ := limiter.Allow("client"); !allowed {
			b.Fatal("request denied")
		}
	}
}

func BenchmarkRateLimiterMiddleware(b *testing.B) {
	limiter, err := NewRateLimiter(RateLimitConfig{Limit: 1_000_000, Window: time.Minute})
	if err != nil {
		b.Fatal(err)
	}
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error { return c.String(http.StatusOK, "ok") })
	kernel := http.NewKernel(router)
	kernel.Use(limiter.Middleware())
	request := httptest.NewRequest(http.MethodGet, "/", nil)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, request)
	}
}
