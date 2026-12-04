package middleware

import (
	"errors"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

func newCORSForTest(t *testing.T, config CORSConfig) *CORS {
	t.Helper()
	cors, err := NewCORS(config)
	if err != nil {
		t.Fatalf("NewCORS: %v", err)
	}
	return cors
}

func serveCORS(t *testing.T, cors *CORS, method string, headers map[string]string) (*httptest.ResponseRecorder, *bool) {
	t.Helper()
	called := false
	router := http.NewRouter()
	router.Handle(method, "/resource", func(c *http.Context) error {
		called = true
		return c.String(http.StatusOK, "ok")
	})
	kernel := http.NewKernel(router)
	kernel.Use(cors.Middleware())

	request := httptest.NewRequest(method, "/resource", nil)
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	return recorder, &called
}

func corsPreflightHeaders(origin, method, headers string) map[string]string {
	values := map[string]string{
		"Origin":                origin,
		corsRequestMethodHeader: method,
	}
	if headers != "" {
		values[corsRequestHeadersHeader] = headers
	}
	return values
}

func hasVary(recorder *httptest.ResponseRecorder, want string) bool {
	for _, value := range recorder.Header().Values("Vary") {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), want) {
				return true
			}
		}
	}
	return false
}

func TestCORSActualRequest(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{
		AllowedOrigins:   []string{"https://app.example.com"},
		ExposedHeaders:   []string{"X-Total"},
		AllowCredentials: true,
	})

	recorder, called := serveCORS(t, cors, http.MethodGet, map[string]string{"Origin": "https://app.example.com"})
	if recorder.Code != http.StatusOK || !*called {
		t.Fatalf("status = %d, called = %v", recorder.Code, *called)
	}
	if got := recorder.Header().Get(corsOriginHeader); got != "https://app.example.com" {
		t.Errorf("origin = %q", got)
	}
	if got := recorder.Header().Get(corsCredentialsHeader); got != "true" {
		t.Errorf("credentials = %q", got)
	}
	if got := recorder.Header().Get(corsExposeHeader); got != "X-Total" {
		t.Errorf("expose = %q", got)
	}
	if !hasVary(recorder, "Origin") {
		t.Error("missing Vary: Origin")
	}

	denied, called := serveCORS(t, cors, http.MethodGet, map[string]string{"Origin": "https://evil.example.com"})
	if denied.Code != http.StatusOK || !*called {
		t.Fatalf("denied simple request status = %d, called = %v", denied.Code, *called)
	}
	if got := denied.Header().Get(corsOriginHeader); got != "" {
		t.Errorf("denied origin header = %q", got)
	}
	if !hasVary(denied, "Origin") {
		t.Error("denied response is missing Vary: Origin")
	}

	noOrigin, _ := serveCORS(t, cors, http.MethodGet, nil)
	if got := noOrigin.Header().Get(corsOriginHeader); got != "" {
		t.Errorf("no-origin header = %q", got)
	}

	wildcardOrigin, _ := serveCORS(t, cors, http.MethodGet, map[string]string{"Origin": "*"})
	if got := wildcardOrigin.Header().Get(corsOriginHeader); got != "" {
		t.Errorf("wildcard origin header = %q", got)
	}
}

func TestCORSWildcard(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{AllowedOrigins: []string{"*"}})
	recorder, _ := serveCORS(t, cors, http.MethodGet, map[string]string{"Origin": "https://any.example.com"})
	if got := recorder.Header().Get(corsOriginHeader); got != "*" {
		t.Errorf("origin = %q", got)
	}
	if hasVary(recorder, "Origin") {
		t.Error("wildcard actual response should not vary by Origin")
	}

	preflight, called := serveCORS(t, cors, http.MethodOptions, corsPreflightHeaders("https://any.example.com", http.MethodPost, ""))
	if preflight.Code != http.StatusNoContent || *called {
		t.Fatalf("preflight status = %d, called = %v", preflight.Code, *called)
	}
	if got := preflight.Header().Get(corsOriginHeader); got != "*" {
		t.Errorf("preflight origin = %q", got)
	}
	if hasVary(preflight, "Origin") {
		t.Error("wildcard preflight should not vary by Origin")
	}
	for _, want := range []string{corsRequestMethodHeader, corsRequestHeadersHeader} {
		if !hasVary(preflight, want) {
			t.Errorf("missing Vary: %s", want)
		}
	}
}

func TestCORSPreflight(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{
		AllowedOrigins:   []string{"https://app.example.com"},
		AllowedMethods:   []string{http.MethodGet, http.MethodPost},
		AllowedHeaders:   []string{"Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           10 * time.Minute,
	})
	recorder, called := serveCORS(t, cors, http.MethodOptions, corsPreflightHeaders(
		"https://app.example.com", http.MethodPost, "content-type, x-csrf-token",
	))
	if recorder.Code != http.StatusNoContent || *called {
		t.Fatalf("status = %d, called = %v", recorder.Code, *called)
	}
	if recorder.Body.Len() != 0 {
		t.Fatalf("body = %q", recorder.Body.String())
	}
	if got := recorder.Header().Get(corsOriginHeader); got != "https://app.example.com" {
		t.Errorf("origin = %q", got)
	}
	if got := recorder.Header().Get(corsMethodsHeader); got != "GET, POST" {
		t.Errorf("methods = %q", got)
	}
	if got := recorder.Header().Get(corsHeadersHeader); got != "Content-Type, X-CSRF-Token" {
		t.Errorf("headers = %q", got)
	}
	if got := recorder.Header().Get(corsMaxAgeHeader); got != "600" {
		t.Errorf("max age = %q", got)
	}
	if got := recorder.Header().Get(corsCredentialsHeader); got != "true" {
		t.Errorf("credentials = %q", got)
	}
	for _, want := range []string{"Origin", corsRequestMethodHeader, corsRequestHeadersHeader} {
		if !hasVary(recorder, want) {
			t.Errorf("missing Vary: %s", want)
		}
	}
}

func TestCORSPreflightDenied(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{
		AllowedOrigins: []string{"https://app.example.com"},
		AllowedMethods: []string{http.MethodGet, http.MethodPost},
		AllowedHeaders: []string{"Content-Type"},
	})
	tests := []struct {
		name    string
		origin  string
		method  string
		headers string
	}{
		{"origin", "https://evil.example.com", http.MethodPost, ""},
		{"method", "https://app.example.com", http.MethodDelete, ""},
		{"header", "https://app.example.com", http.MethodPost, "Authorization"},
		{"invalid header", "https://app.example.com", http.MethodPost, "bad header"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder, called := serveCORS(t, cors, http.MethodOptions, corsPreflightHeaders(test.origin, test.method, test.headers))
			if recorder.Code != http.StatusForbidden || *called {
				t.Fatalf("status = %d, called = %v", recorder.Code, *called)
			}
			if got := recorder.Header().Get(corsOriginHeader); got != "" {
				t.Errorf("origin header = %q", got)
			}
			if strings.Contains(recorder.Body.String(), test.origin) {
				t.Errorf("origin leaked: %q", recorder.Body.String())
			}
			for _, want := range []string{"Origin", corsRequestMethodHeader, corsRequestHeadersHeader} {
				if !hasVary(recorder, want) {
					t.Errorf("missing Vary: %s", want)
				}
			}
		})
	}
}

func TestCORSOptionsWithoutPreflightReachesHandler(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{AllowedOrigins: []string{"https://app.example.com"}})
	recorder, called := serveCORS(t, cors, http.MethodOptions, map[string]string{"Origin": "https://app.example.com"})
	if recorder.Code != http.StatusOK || !*called {
		t.Fatalf("status = %d, called = %v", recorder.Code, *called)
	}
	if got := recorder.Header().Get(corsOriginHeader); got != "https://app.example.com" {
		t.Errorf("origin = %q", got)
	}
}

func TestCORSAllowOriginFunc(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{
		AllowOriginFunc: func(origin string) bool {
			return origin == "https://dynamic.example.com"
		},
	})
	recorder, _ := serveCORS(t, cors, http.MethodGet, map[string]string{"Origin": "https://dynamic.example.com"})
	if got := recorder.Header().Get(corsOriginHeader); got != "https://dynamic.example.com" {
		t.Errorf("allowed origin = %q", got)
	}
	denied, _ := serveCORS(t, cors, http.MethodGet, map[string]string{"Origin": "https://other.example.com"})
	if got := denied.Header().Get(corsOriginHeader); got != "" {
		t.Errorf("denied origin = %q", got)
	}

	preflight, called := serveCORS(t, cors, http.MethodOptions, corsPreflightHeaders(
		"https://dynamic.example.com", http.MethodGet, "",
	))
	if preflight.Code != http.StatusNoContent || *called {
		t.Fatalf("preflight status = %d, called = %v", preflight.Code, *called)
	}
}

func TestCORSValidation(t *testing.T) {
	tests := []struct {
		name   string
		config CORSConfig
	}{
		{"no origins", CORSConfig{}},
		{"wildcard with credentials", CORSConfig{AllowedOrigins: []string{"*"}, AllowCredentials: true}},
		{"wildcard and explicit", CORSConfig{AllowedOrigins: []string{"*", "https://app.example.com"}}},
		{"missing scheme", CORSConfig{AllowedOrigins: []string{"app.example.com"}}},
		{"origin path", CORSConfig{AllowedOrigins: []string{"https://app.example.com/path"}}},
		{"origin userinfo", CORSConfig{AllowedOrigins: []string{"https://user@app.example.com"}}},
		{"origin query", CORSConfig{AllowedOrigins: []string{"https://app.example.com?x=1"}}},
		{"origin comma", CORSConfig{AllowedOrigins: []string{"https://app.example.com,https://evil.example.com"}}},
		{"origin newline", CORSConfig{AllowedOrigins: []string{"https://app.example.com\r\nX-Injected: yes"}}},
		{"empty origin", CORSConfig{AllowedOrigins: []string{""}}},
		{"invalid method", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, AllowedMethods: []string{"GE T"}}},
		{"empty method", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, AllowedMethods: []string{""}}},
		{"wildcard method", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, AllowedMethods: []string{"*"}}},
		{"invalid header", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, AllowedHeaders: []string{"Bad Header"}}},
		{"wildcard header", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, AllowedHeaders: []string{"*"}}},
		{"invalid exposed header", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, ExposedHeaders: []string{"Bad Header"}}},
		{"wildcard exposed header", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, ExposedHeaders: []string{"*"}}},
		{"negative max age", CORSConfig{AllowedOrigins: []string{"https://app.example.com"}, MaxAge: -time.Second}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := NewCORS(test.config); !errors.Is(err, ErrInvalidCORS) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestCORSOriginNormalization(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{AllowedOrigins: []string{"https://app.example.com/"}})
	recorder, _ := serveCORS(t, cors, http.MethodGet, map[string]string{"Origin": "https://app.example.com"})
	if got := recorder.Header().Get(corsOriginHeader); got != "https://app.example.com" {
		t.Errorf("origin = %q", got)
	}

	null := newCORSForTest(t, CORSConfig{AllowedOrigins: []string{"null"}})
	nullRecorder, _ := serveCORS(t, null, http.MethodGet, map[string]string{"Origin": "null"})
	if got := nullRecorder.Header().Get(corsOriginHeader); got != "null" {
		t.Errorf("null origin = %q", got)
	}
}

func TestCORSMaxAge(t *testing.T) {
	tests := []struct {
		maxAge time.Duration
		want   string
	}{
		{0, ""},
		{48 * time.Hour, strconv.Itoa(int((24 * time.Hour) / time.Second))},
		{500 * time.Millisecond, "1"},
	}
	for _, test := range tests {
		cors := newCORSForTest(t, CORSConfig{
			AllowedOrigins: []string{"https://app.example.com"},
			MaxAge:         test.maxAge,
		})
		recorder, _ := serveCORS(t, cors, http.MethodOptions, corsPreflightHeaders(
			"https://app.example.com", http.MethodGet, "",
		))
		if got := recorder.Header().Get(corsMaxAgeHeader); got != test.want {
			t.Errorf("max age = %q, want %q", got, test.want)
		}
	}
}

func TestCORSNilGuard(t *testing.T) {
	t.Run("nil middleware", func(t *testing.T) {
		var cors *CORS
		err := cors.Middleware()(nil)(nil)
		if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("nil context", func(t *testing.T) {
		cors := newCORSForTest(t, CORSConfig{AllowedOrigins: []string{"https://app.example.com"}})
		err := cors.Middleware()(nil)(nil)
		if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
			t.Fatalf("error = %v", err)
		}
	})
}

func TestCORSDuplicateVary(t *testing.T) {
	cors := newCORSForTest(t, CORSConfig{AllowedOrigins: []string{"https://app.example.com"}})
	router := http.NewRouter()
	router.Get("/resource", func(c *http.Context) error {
		return c.String(http.StatusOK, "ok")
	})
	kernel := http.NewKernel(router)
	kernel.Use(cors.Middleware())

	request := httptest.NewRequest(http.MethodGet, "/resource", nil)
	request.Header.Set("Origin", "https://app.example.com")
	recorder := httptest.NewRecorder()
	recorder.Header().Add("Vary", "origin, Accept-Encoding")
	kernel.ServeHTTP(recorder, request)

	origins := 0
	for _, value := range recorder.Header().Values("Vary") {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), "origin") {
				origins++
			}
		}
	}
	if origins != 1 {
		t.Fatalf("Origin vary count = %d, values = %q", origins, recorder.Header().Values("Vary"))
	}
	if !hasVary(recorder, "Accept-Encoding") {
		t.Errorf("existing Vary values were lost: %q", recorder.Header().Values("Vary"))
	}
}
