package view

import (
	"bytes"
	"errors"
	"html/template"
	stdhttp "net/http"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Toolifya/bracket/http"
)

func testSpec() Spec {
	return Spec{
		Layout: "views/layout.html",
		Partials: []File{
			{Name: "partials/footer", Path: "views/partials/footer.html"},
		},
		Pages: []File{
			{Name: "home", Path: "views/home.html"},
			{Name: "users/show", Path: "views/users/show.html"},
		},
	}
}

func testFS() fstest.MapFS {
	return fstest.MapFS{
		"views/layout.html":          &fstest.MapFile{Data: []byte(`<!doctype html><title>{{.Title}}</title><body>{{template "content" .}}</body>`)},
		"views/home.html":            &fstest.MapFile{Data: []byte(`<h1>{{.Title}}</h1>{{template "partials/footer" .}}`)},
		"views/users/show.html":      &fstest.MapFile{Data: []byte(`<p>user {{.ID}}</p>`)},
		"views/partials/footer.html": &fstest.MapFile{Data: []byte(`<footer>{{.Message}}</footer>`)},
	}
}

type recordWriter struct {
	header stdhttp.Header
	body   bytes.Buffer
	status int
	wrote  bool
}

func newRecordWriter() *recordWriter {
	return &recordWriter{header: make(stdhttp.Header)}
}

func (w *recordWriter) Header() stdhttp.Header { return w.header }

func (w *recordWriter) WriteHeader(status int) {
	w.status = status
	w.wrote = true
}

func (w *recordWriter) Write(body []byte) (int, error) {
	w.wrote = true
	return w.body.Write(body)
}

func TestNewAndRenderWithLayout(t *testing.T) {
	engine, err := New(testFS(), testSpec())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if names := engine.Names(); len(names) != 2 || names[0] != "home" || names[1] != "users/show" {
		t.Fatalf("Names = %#v", names)
	}
	if !engine.Has("home") || engine.Has("missing") {
		t.Fatal("Has returned an unexpected result")
	}

	var output bytes.Buffer
	err = engine.RenderWriter(&output, "home", map[string]string{
		"Title":   "<bracket>",
		"Message": "merhaba & hoş geldin",
	})
	if err != nil {
		t.Fatalf("RenderWriter: %v", err)
	}
	got := output.String()
	for _, want := range []string{
		"<!doctype html>",
		"&lt;bracket&gt;",
		"merhaba &amp; hoş geldin",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output does not contain %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "<bracket>") {
		t.Error("html/template did not escape the title")
	}
}

func TestRenderWritesOnlyOnSuccess(t *testing.T) {
	files := fstest.MapFS{
		"views/layout.html": &fstest.MapFile{Data: []byte(`{{template "content" .}}`)},
		"views/home.html":   &fstest.MapFile{Data: []byte(`<p>{{index .Items 2}}</p>`)},
	}
	engine, err := New(files, Spec{
		Layout: "views/layout.html",
		Pages:  []File{{Name: "home", Path: "views/home.html"}},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var output bytes.Buffer
	err = engine.RenderWriter(&output, "home", map[string]any{"Items": []string{"one"}})
	var renderError *RenderError
	if !errors.As(err, &renderError) {
		t.Fatalf("error = %v, want *RenderError", err)
	}
	if output.Len() != 0 {
		t.Errorf("partial output = %q", output.String())
	}

	recorder := newRecordWriter()
	requestContext := http.NewContext(recorder, nil)
	err = engine.Render(requestContext, http.StatusCreated, "home", map[string]any{"Items": []string{"one"}})
	if !errors.As(err, &renderError) {
		t.Fatalf("error = %v, want *RenderError", err)
	}
	if recorder.wrote {
		t.Error("Render wrote a response after a template error")
	}
}

func TestLayoutlessRender(t *testing.T) {
	files := fstest.MapFS{
		"views/plain.html": &fstest.MapFile{Data: []byte(`<p>{{.}}</p>`)},
	}
	engine, err := New(files, Spec{Pages: []File{{Name: "plain", Path: "views/plain.html"}}})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var output bytes.Buffer
	if err := engine.RenderWriter(&output, "plain", "<safe>"); err != nil {
		t.Fatalf("RenderWriter: %v", err)
	}
	if got := output.String(); got != "<p>&lt;safe&gt;</p>" {
		t.Fatalf("output = %q", got)
	}
}

func TestNewErrors(t *testing.T) {
	if _, err := New(nil, testSpec()); !errors.Is(err, ErrNilFS) {
		t.Fatalf("nil filesystem error = %v", err)
	}

	tests := []struct {
		name string
		spec Spec
	}{
		{name: "no pages", spec: Spec{}},
		{name: "empty page name", spec: Spec{Pages: []File{{Name: "", Path: "views/home.html"}}}},
		{name: "reserved page name", spec: Spec{Pages: []File{{Name: "layout", Path: "views/home.html"}}}},
		{name: "duplicate page name", spec: Spec{Pages: []File{
			{Name: "home", Path: "views/home.html"},
			{Name: "home", Path: "views/other.html"},
		}}},
		{name: "page and partial conflict", spec: Spec{
			Pages:    []File{{Name: "home", Path: "views/home.html"}},
			Partials: []File{{Name: "home", Path: "views/partials/home.html"}},
		}},
		{name: "invalid page path", spec: Spec{Pages: []File{{Name: "home", Path: "../views/home.html"}}}},
		{name: "invalid layout path", spec: Spec{
			Layout: "../layout.html",
			Pages:  []File{{Name: "home", Path: "views/home.html"}},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := New(testFS(), test.spec)
			if !errors.Is(err, ErrInvalidSpec) {
				t.Fatalf("error = %v, want %v", err, ErrInvalidSpec)
			}
		})
	}

	_, err := New(testFS(), testSpec(), WithFuncs(template.FuncMap{"bad": 42}))
	if !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("invalid function error = %v", err)
	}
}

func TestNewTemplateErrors(t *testing.T) {
	t.Run("missing layout", func(t *testing.T) {
		files := testFS()
		delete(files, "views/layout.html")
		_, err := New(files, testSpec())
		var templateError *TemplateError
		if !errors.As(err, &templateError) || templateError.Path != "views/layout.html" {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("missing partial", func(t *testing.T) {
		files := testFS()
		delete(files, "views/partials/footer.html")
		_, err := New(files, testSpec())
		var templateError *TemplateError
		if !errors.As(err, &templateError) || templateError.Path != "views/partials/footer.html" {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("missing page", func(t *testing.T) {
		files := testFS()
		delete(files, "views/home.html")
		_, err := New(files, testSpec())
		var templateError *TemplateError
		if !errors.As(err, &templateError) || templateError.Path != "views/home.html" {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("bad syntax", func(t *testing.T) {
		files := testFS()
		files["views/home.html"] = &fstest.MapFile{Data: []byte(`{{if}}`)}
		_, err := New(files, testSpec())
		var templateError *TemplateError
		if !errors.As(err, &templateError) || templateError.Path != "views/home.html" {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestRenderErrors(t *testing.T) {
	engine, err := New(testFS(), testSpec())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var output bytes.Buffer
	err = engine.RenderWriter(&output, "missing", nil)
	var unknown *UnknownViewError
	if !errors.As(err, &unknown) || unknown.Name != "missing" || len(unknown.Available) != 2 {
		t.Fatalf("error = %v", err)
	}
	if output.Len() != 0 {
		t.Errorf("output = %q", output.String())
	}

	var nilEngine *Engine
	if err := nilEngine.RenderWriter(&output, "home", nil); !errors.Is(err, ErrNilEngine) {
		t.Fatalf("nil engine error = %v", err)
	}
	if err := engine.RenderWriter(nil, "home", nil); !errors.Is(err, ErrNilWriter) {
		t.Fatalf("nil writer error = %v", err)
	}
	if err := engine.Render(nil, http.StatusOK, "home", nil); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context error = %v", err)
	}
	requestContext := http.NewContext(nil, nil)
	if err := engine.Render(requestContext, http.StatusOK, "home", nil); !errors.Is(err, ErrNilWriter) {
		t.Fatalf("nil context writer error = %v", err)
	}
	if names := nilEngine.Names(); names != nil {
		t.Fatalf("nil Names = %#v", names)
	}
	if nilEngine.Has("home") {
		t.Fatal("nil Has = true")
	}
}

func TestRenderContext(t *testing.T) {
	engine, err := New(testFS(), testSpec())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	recorder := newRecordWriter()
	requestContext := http.NewContext(recorder, nil)
	err = engine.Render(requestContext, http.StatusCreated, "users/show", map[string]string{"ID": "42"})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	if recorder.status != http.StatusCreated {
		t.Errorf("status = %d", recorder.status)
	}
	if got := recorder.header.Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type = %q", got)
	}
	if !strings.Contains(recorder.body.String(), "user 42") {
		t.Errorf("body = %q", recorder.body.String())
	}
}

func TestWithFuncs(t *testing.T) {
	files := fstest.MapFS{
		"views/page.html": &fstest.MapFile{Data: []byte(`<p>{{upper .}}</p>`)},
	}
	funcs := template.FuncMap{"upper": strings.ToUpper}
	engine, err := New(files, Spec{Pages: []File{{Name: "page", Path: "views/page.html"}}}, WithFuncs(funcs))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	funcs["upper"] = strings.ToLower

	var output bytes.Buffer
	if err := engine.RenderWriter(&output, "page", "bracket"); err != nil {
		t.Fatalf("RenderWriter: %v", err)
	}
	if got := output.String(); got != "<p>BRACKET</p>" {
		t.Fatalf("output = %q", got)
	}
}

func TestNilOptionIsIgnored(t *testing.T) {
	engine, err := New(testFS(), testSpec(), nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var output bytes.Buffer
	if err := engine.RenderWriter(&output, "home", map[string]string{"Title": "x", "Message": "y"}); err != nil {
		t.Fatalf("RenderWriter: %v", err)
	}
}
