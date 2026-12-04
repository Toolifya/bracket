package view

import (
	"io"
	"testing"
	"testing/fstest"
)

func BenchmarkRender(b *testing.B) {
	fsys := fstest.MapFS{
		"layout.html":          &fstest.MapFile{Data: []byte(`<html><body>{{template "content" .}}<footer>{{.Footer}}</footer></body></html>`)},
		"home.html":            &fstest.MapFile{Data: []byte(`<h1>{{.Title}}</h1><p>{{.Message}}</p>`)},
		"partials/footer.html": &fstest.MapFile{Data: []byte(`<footer>{{.Footer}}</footer>`)},
	}
	engine, err := New(fsys, Spec{
		Layout:   "layout.html",
		Partials: []File{{Name: "partials/footer", Path: "partials/footer.html"}},
		Pages:    []File{{Name: "home", Path: "home.html"}},
	})
	if err != nil {
		b.Fatal(err)
	}
	data := map[string]string{"Title": "Ana sayfa", "Message": "merhaba", "Footer": "alt bilgi"}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := engine.RenderWriter(io.Discard, "home", data); err != nil {
			b.Fatal(err)
		}
	}
}
