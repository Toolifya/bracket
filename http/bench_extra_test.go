package http

import (
	"bytes"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func BenchmarkBindJSONValidate(b *testing.B) {
	payload := []byte(`{"name":"ada","email":"ada@example.com"}`)
	ctx := NewContext(httptest.NewRecorder(), httptest.NewRequest(MethodPost, "/", nil))
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx.Request.Body = io.NopCloser(bytes.NewReader(payload))
		ctx.Request.ContentLength = int64(len(payload))
		var input bindInput
		if err := ctx.BindJSON(&input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkBindForm(b *testing.B) {
	ctx, _ := newTestContext(MethodGet, "/?name=ada&tags=go&tags=web", "")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var input formBindInput
		if err := ctx.BindForm(&input); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStaticServe(b *testing.B) {
	dir := b.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.css"), []byte("body{color:#000}"), 0o644); err != nil {
		b.Fatal(err)
	}
	kernel := NewKernel(NewRouter())
	kernel.Router().Static("/assets", dir)
	request := httptest.NewRequest(MethodGet, "/assets/app.css", nil)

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
