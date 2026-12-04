package main

import (
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestExampleStaticAssets(t *testing.T) {
	recorder := serve(http.MethodGet, "/assets/hello.txt", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "hello static") {
		t.Fatalf("body = %q", recorder.Body.String())
	}
	if recorder.Header().Get("ETag") == "" {
		t.Error("missing ETag")
	}

	recorder = serve(http.MethodGet, "/assets/missing.txt", "", nil)
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("missing status = %d", recorder.Code)
	}
}
