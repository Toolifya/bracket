package middleware

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

func runCacheControl(t *testing.T, config CacheControlConfig) string {
	t.Helper()
	kernel := http.NewKernel(http.NewRouter())
	kernel.Router().Get("/", func(c *http.Context) error { return c.NoContent(http.StatusOK) })
	kernel.Use(CacheControlWith(config))
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(stdhttp.MethodGet, "/", nil))
	return recorder.Header().Get("Cache-Control")
}

func TestCacheControl(t *testing.T) {
	if got := runCacheControl(t, CacheControlConfig{MaxAge: 5 * time.Minute}); got != "private, max-age=300" {
		t.Fatalf("private cache-control = %q", got)
	}
	if got := runCacheControl(t, CacheControlConfig{MaxAge: time.Hour, Public: true, MustRevalidate: true}); got != "public, max-age=3600, must-revalidate" {
		t.Fatalf("public cache-control = %q", got)
	}
	if got := runCacheControl(t, CacheControlConfig{NoStore: true, Public: true}); got != "no-store" {
		t.Fatalf("no-store cache-control = %q", got)
	}
}
