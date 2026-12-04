package http

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func staticFixture(t *testing.T) string {
	t.Helper()
	parent := t.TempDir()
	dir := filepath.Join(parent, "public")
	if err := os.MkdirAll(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"index.html":        "<h1>home</h1>",
		"app.js":            "console.log(1)",
		"nested/index.html": "nested",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(parent, "secret.txt"), []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(parent, "secret.txt"), filepath.Join(dir, "escape.txt")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	return dir
}

func TestStaticServesFiles(t *testing.T) {
	dir := staticFixture(t)
	kernel := NewKernel(NewRouter())
	kernel.Router().Static("/assets", dir)

	recorder := perform(kernel, MethodGet, "/assets/index.html", "")
	if recorder.Code != StatusOK || !strings.Contains(recorder.Body.String(), "home") {
		t.Fatalf("index = %d %q", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("content type = %q", got)
	}
	if recorder.Header().Get("ETag") == "" {
		t.Error("missing ETag")
	}

	recorder = perform(kernel, MethodGet, "/assets", "")
	if recorder.Code != StatusOK || !strings.Contains(recorder.Body.String(), "home") {
		t.Fatalf("directory root = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = perform(kernel, MethodGet, "/assets/nested", "")
	if recorder.Code != StatusOK || recorder.Body.String() != "nested" {
		t.Fatalf("nested index = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = perform(kernel, MethodGet, "/assets/app.js", "")
	if recorder.Code != StatusOK || recorder.Body.String() != "console.log(1)" {
		t.Fatalf("js = %d %q", recorder.Code, recorder.Body.String())
	}
	etag := recorder.Header().Get("ETag")

	request := httptest.NewRequest(MethodGet, "/assets/app.js", nil)
	request.Header.Set("If-None-Match", etag)
	conditional := httptest.NewRecorder()
	kernel.ServeHTTP(conditional, request)
	if conditional.Code != StatusNotModified {
		t.Fatalf("conditional = %d, want 304", conditional.Code)
	}

	head := perform(kernel, MethodHead, "/assets/app.js", "")
	if head.Code != StatusOK || head.Body.Len() != 0 {
		t.Fatalf("head = %d %q", head.Code, head.Body.String())
	}
}

func TestStaticRejectsMissingAndEscapes(t *testing.T) {
	dir := staticFixture(t)
	kernel := NewKernel(NewRouter())
	kernel.Router().Static("/assets", dir)

	for _, target := range []string{
		"/assets/missing.txt",
		"/assets/escape.txt", // symlink to a file outside the root
		"/assets/../secret.txt",
	} {
		if recorder := perform(kernel, MethodGet, target, ""); recorder.Code != StatusNotFound {
			t.Errorf("%s = %d, want 404", target, recorder.Code)
		}
	}
}

func TestStaticFS(t *testing.T) {
	fsys := fstest.MapFS{
		"index.html":      &fstest.MapFile{Data: []byte("root")},
		"app.css":         &fstest.MapFile{Data: []byte("body{}")},
		"docs/index.html": &fstest.MapFile{Data: []byte("docs")},
	}
	kernel := NewKernel(NewRouter())
	kernel.Router().StaticFS("/static", fsys)

	recorder := perform(kernel, MethodGet, "/static/app.css", "")
	if recorder.Code != StatusOK || recorder.Body.String() != "body{}" {
		t.Fatalf("css = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = perform(kernel, MethodGet, "/static", "")
	if recorder.Code != StatusOK || recorder.Body.String() != "root" {
		t.Fatalf("root index = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = perform(kernel, MethodGet, "/static/docs", "")
	if recorder.Code != StatusOK || recorder.Body.String() != "docs" {
		t.Fatalf("docs index = %d %q", recorder.Code, recorder.Body.String())
	}

	if recorder := perform(kernel, MethodGet, "/static/missing", ""); recorder.Code != StatusNotFound {
		t.Fatalf("missing = %d, want 404", recorder.Code)
	}
}

func TestStaticPathHelpers(t *testing.T) {
	for input, want := range map[string]string{
		"assets":      "/assets",
		"/assets/":    "/assets",
		"/":           "/",
		"a/b":         "/a/b",
		"/a/../b":     "/b",
		"  /assets  ": "/assets",
	} {
		if got := normalizeStaticPrefix(input); got != want {
			t.Errorf("normalizeStaticPrefix(%q) = %q, want %q", input, got, want)
		}
	}
	for input, want := range map[string]string{
		"":            "",
		"a/b":         "a/b",
		"../x":        "x",
		"/etc/passwd": "etc/passwd",
		`..\..\x`:     "x",
	} {
		if got := cleanStaticPath(input); got != want {
			t.Errorf("cleanStaticPath(%q) = %q, want %q", input, got, want)
		}
	}
}
