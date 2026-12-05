package http

import (
	"net/http/httptest"
	"testing"
)

func TestRedirectRejectsDangerousSchemes(t *testing.T) {
	ctx := NewContext(httptest.NewRecorder(), httptest.NewRequest(MethodGet, "/", nil))
	for _, target := range []string{
		"javascript:alert(1)",
		"data:text/html,x",
		"vbscript:msgbox(1)",
		"/ok\nX-Injected: yes",
	} {
		if err := ctx.Redirect(StatusFound, target); err == nil {
			t.Fatalf("Redirect(%q) succeeded", target)
		}
	}
}

func TestRedirectLocal(t *testing.T) {
	recorder := httptest.NewRecorder()
	ctx := NewContext(recorder, httptest.NewRequest(MethodGet, "/", nil))
	if err := ctx.RedirectLocal(StatusFound, "/login?next=/home"); err != nil {
		t.Fatalf("RedirectLocal: %v", err)
	}
	if location := recorder.Header().Get("Location"); location != "/login?next=/home" {
		t.Fatalf("Location = %q", location)
	}
	for _, target := range []string{
		"https://evil.example",
		"//evil.example",
		"/\\evil.example",
		"\\evil.example",
		"javascript:alert(1)",
		"/bad\nX-Injected: yes",
	} {
		if err := ctx.RedirectLocal(StatusFound, target); err == nil {
			t.Fatalf("RedirectLocal(%q) succeeded", target)
		}
	}
}
