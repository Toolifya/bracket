package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func compressBenchKernel(withCompress bool) *http.Kernel {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error {
		return c.JSON(http.StatusOK, map[string]string{"status": "ok"})
	})
	kernel := http.NewKernel(router)
	if withCompress {
		kernel.Use(Compress())
	}
	return kernel
}

func BenchmarkKernelJSONBaseline(b *testing.B) {
	kernel := compressBenchKernel(false)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, request)
	}
}

func BenchmarkKernelJSONGzip(b *testing.B) {
	kernel := compressBenchKernel(true)
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, request)
	}
}
