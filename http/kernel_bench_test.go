package http

import (
	stdhttp "net/http"
	"net/http/httptest"
	"testing"
)

type benchResponseWriter struct {
	header stdhttp.Header
}

func (w *benchResponseWriter) Header() stdhttp.Header {
	if w.header == nil {
		w.header = make(stdhttp.Header, 8)
	}
	return w.header
}

func (w *benchResponseWriter) Write(p []byte) (int, error) { return len(p), nil }
func (w *benchResponseWriter) WriteHeader(int)             {}

func benchKernel(middleware int) *Kernel {
	router := NewRouter()
	router.Get("/health", func(c *Context) error { return c.NoContent(StatusOK) })
	kernel := NewKernel(router)
	noop := func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error { return next(c) }
	}
	for i := 0; i < middleware; i++ {
		kernel.Use(noop)
	}
	return kernel
}

func benchmarkKernel(b *testing.B, middleware int) {
	kernel := benchKernel(middleware)
	request := httptest.NewRequest(MethodGet, "/health", nil)
	writer := &benchResponseWriter{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kernel.ServeHTTP(writer, request)
	}
}

func BenchmarkKernelNoMiddleware(b *testing.B) {
	benchmarkKernel(b, 0)
}

func BenchmarkKernelWithMiddleware(b *testing.B) {
	benchmarkKernel(b, 5)
}

func BenchmarkChainBuild(b *testing.B) {
	kernel := benchKernel(5)
	noop := kernel.middleware[0]
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = Chain(kernel.dispatch, noop, noop, noop, noop, noop)
	}
}

func BenchmarkChainCached(b *testing.B) {
	kernel := benchKernel(5)
	_ = kernel.chain()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = kernel.chain()
	}
}

func BenchmarkContextJSON(b *testing.B) {
	writer := &benchResponseWriter{}
	request := httptest.NewRequest(MethodGet, "/", nil)
	ctx := NewContext(writer, request)
	value := map[string]string{"status": "ok"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := ctx.JSON(StatusOK, value); err != nil {
			b.Fatal(err)
		}
	}
}
