package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func TestSecureHeadersDefaults(t *testing.T) {
	handler := SecureHeaders()(func(*http.Context) error { return nil })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	want := map[string]string{
		"Content-Security-Policy": "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'",
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "DENY",
		"Referrer-Policy":         "no-referrer",
		"Permissions-Policy":      "camera=(), microphone=(), geolocation=()",
	}
	for name, value := range want {
		if got := recorder.Header().Get(name); got != value {
			t.Errorf("%s = %q, want %q", name, got, value)
		}
	}
	if got := recorder.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS default = %q", got)
	}
	if got := recorder.Header().Get("Server"); got != "" {
		t.Errorf("unexpected Server header %q", got)
	}
}

func TestSecureHeadersCustomAndOmitted(t *testing.T) {
	config := SecurityHeaders{
		ContentSecurityPolicy: "default-src 'none'",
		FrameOptions:          "SAMEORIGIN",
		HSTS:                  "max-age=31536000; includeSubDomains",
	}
	handler := SecureHeadersWith(config)(func(*http.Context) error { return nil })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if got := recorder.Header().Get("Content-Security-Policy"); got != config.ContentSecurityPolicy {
		t.Errorf("CSP = %q", got)
	}
	if got := recorder.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Errorf("frame options = %q", got)
	}
	if got := recorder.Header().Get("Strict-Transport-Security"); got != config.HSTS {
		t.Errorf("HSTS = %q", got)
	}
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "" {
		t.Errorf("empty field was set: %q", got)
	}
}

func TestSecureHeadersSkipsUnsafeValues(t *testing.T) {
	handler := SecureHeadersWith(SecurityHeaders{FrameOptions: "DENY\r\nX-Injected: yes"})(func(*http.Context) error { return nil })
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	if err := handler(http.NewContext(recorder, request)); err != nil {
		t.Fatalf("handler: %v", err)
	}
	if got := recorder.Header().Get("X-Frame-Options"); got != "" {
		t.Fatalf("unsafe header was set: %q", got)
	}
}

func TestSecureHeadersRejectsMissingContext(t *testing.T) {
	err := SecureHeaders()(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}
