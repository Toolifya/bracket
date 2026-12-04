package main

import (
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestExampleSearch(t *testing.T) {
	recorder := serve(http.MethodGet, "/search?q=ada&page=2", "", nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	for _, want := range []string{`"q":"ada"`, `"page":2`} {
		if !strings.Contains(recorder.Body.String(), want) {
			t.Errorf("body does not contain %q: %s", want, recorder.Body.String())
		}
	}

	recorder = serve(http.MethodGet, "/search?q=a", "", nil)
	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("invalid status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "must be at least 2 characters") {
		t.Errorf("body = %q", recorder.Body.String())
	}
}
