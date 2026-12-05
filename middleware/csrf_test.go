package middleware

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/session"
)

func newCSRFKernel(config CSRFConfig) *http.Kernel {
	manager := session.New(session.NewMemoryStore(), session.WithCookieName("csrf_test"))
	router := http.NewRouter()
	router.Get("/form", func(c *http.Context) error { return c.String(http.StatusOK, "%s", CSRFToken(c)) })
	router.Post("/change", func(c *http.Context) error { return c.String(http.StatusOK, "changed") })
	router.Post("/api/change", func(c *http.Context) error { return c.String(http.StatusOK, "api changed") })
	router.Get("/rotate", func(c *http.Context) error {
		token, err := RotateCSRFToken(c)
		if err != nil {
			return err
		}
		return c.String(http.StatusOK, "%s", token)
	})
	kernel := http.NewKernel(router)
	kernel.Use(manager.Middleware(), CSRFWith(config))
	return kernel
}

func csrfForm(t *testing.T, kernel *http.Kernel, cookie string) (string, string) {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/form", nil)
	if cookie != "" {
		request.Header.Set("Cookie", cookie)
	}
	kernel.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("form status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	token := recorder.Body.String()
	if token == "" {
		t.Fatal("empty CSRF token")
	}
	if cookies := recorder.Result().Cookies(); len(cookies) > 0 {
		if cookies[0].Value == "" {
			t.Fatal("empty session cookie")
		}
		cookie = cookies[0].Name + "=" + cookies[0].Value
	}
	if cookie == "" {
		t.Fatal("missing session cookie")
	}
	return token, cookie
}

func csrfPost(kernel *http.Kernel, cookie, header, token string, form bool) *httptest.ResponseRecorder {
	body := strings.NewReader("")
	headers := make(map[string]string)
	if form {
		body = strings.NewReader(url.Values{DefaultCSRFFormField: {token}}.Encode())
		headers["Content-Type"] = "application/x-www-form-urlencoded"
	} else if header != "" && token != "" {
		headers[header] = token
	}
	request := httptest.NewRequest(http.MethodPost, "/change", body)
	if cookie != "" {
		request.Header.Set("Cookie", cookie)
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	return recorder
}

func TestCSRFExcept(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{Except: []string{"/change", "/api/*"}})
	recorder := csrfPost(kernel, "", "", "", false)
	if recorder.Code != http.StatusOK {
		t.Fatalf("exempt status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if !csrfExempt("/api/v1/todos", []string{"/api/*"}) {
		t.Fatal("prefix exception did not match")
	}
	if csrfExempt("/apix", []string{"/api/*"}) {
		t.Fatal("prefix exception matched a sibling path")
	}
	if !csrfExempt("/health", []string{"/health"}) {
		t.Fatal("exact exception did not match")
	}
}

// TestCSRFExceptRejectsDotSegmentBypass ensures that a request which the router
// canonicalizes to a protected path cannot use a dot segment to match an exempt
// prefix. "/api/../change" must be treated as "/change" for the exemption check.
func TestCSRFExceptRejectsDotSegmentBypass(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{Except: []string{"/api/*"}})

	for _, target := range []string{"/api/../change", "/api/%2e%2e/change", "/api/v1/../../change"} {
		request := httptest.NewRequest(http.MethodPost, target, strings.NewReader(""))
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusForbidden {
			t.Fatalf("%s status = %d, want 403; body = %q", target, recorder.Code, recorder.Body.String())
		}
	}

	// A genuinely exempt path still works without a token.
	request := httptest.NewRequest(http.MethodPost, "/api/change", strings.NewReader(""))
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("exempt /api/change status = %d, want 200; body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestCSRFSafeRequestIssuesStableToken(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{})
	token, cookie := csrfForm(t, kernel, "")
	if len(token) != 43 {
		t.Fatalf("token length = %d, want 43", len(token))
	}
	second, _ := csrfForm(t, kernel, cookie)
	if second != token {
		t.Fatalf("token changed on safe request: %q vs %q", token, second)
	}
}

func TestCSRFRejectsMissingAndWrongTokens(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{})
	token, cookie := csrfForm(t, kernel, "")
	missing := csrfPost(kernel, cookie, "", "", false)
	if missing.Code != http.StatusForbidden {
		t.Fatalf("missing status = %d", missing.Code)
	}
	if strings.Contains(missing.Body.String(), token) {
		t.Fatalf("token leaked in error: %q", missing.Body.String())
	}
	wrong := csrfPost(kernel, cookie, DefaultCSRFHeader, strings.Repeat("x", len(token)), false)
	if wrong.Code != http.StatusForbidden {
		t.Fatalf("wrong status = %d", wrong.Code)
	}
}

func TestCSRFAcceptsHeaderAndFormToken(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{})
	token, cookie := csrfForm(t, kernel, "")
	header := csrfPost(kernel, cookie, DefaultCSRFHeader, token, false)
	if header.Code != http.StatusOK {
		t.Fatalf("header status = %d, body = %q", header.Code, header.Body.String())
	}
	form := csrfPost(kernel, cookie, "", token, true)
	if form.Code != http.StatusOK {
		t.Fatalf("form status = %d, body = %q", form.Code, form.Body.String())
	}
}

func TestCSRFWithCustomNames(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{Header: "X-XSRF-Token", FormField: "_token"})
	token, cookie := csrfForm(t, kernel, "")
	header := csrfPost(kernel, cookie, "X-XSRF-Token", token, false)
	if header.Code != http.StatusOK {
		t.Fatalf("header status = %d", header.Code)
	}
	request := httptest.NewRequest(http.MethodPost, "/change", strings.NewReader(url.Values{"_token": {token}}.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Cookie", cookie)
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("custom form status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestCSRFRequiresSession(t *testing.T) {
	router := http.NewRouter()
	router.Get("/", func(*http.Context) error { return nil })
	kernel := http.NewKernel(router)
	kernel.Use(CSRF())
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestCSRFRotateInvalidatesOldToken(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{})
	token, cookie := csrfForm(t, kernel, "")
	request := httptest.NewRequest(http.MethodGet, "/rotate", nil)
	request.Header.Set("Cookie", cookie)
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("rotate status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	rotated := recorder.Body.String()
	if rotated == "" || rotated == token {
		t.Fatalf("rotated token = %q (old %q)", rotated, token)
	}
	old := csrfPost(kernel, cookie, DefaultCSRFHeader, token, false)
	if old.Code != http.StatusForbidden {
		t.Fatalf("old token status = %d", old.Code)
	}
	current := csrfPost(kernel, cookie, DefaultCSRFHeader, rotated, false)
	if current.Code != http.StatusOK {
		t.Fatalf("new token status = %d, body = %q", current.Code, current.Body.String())
	}
}

func TestCSRFRejectsQueryToken(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{})
	token, cookie := csrfForm(t, kernel, "")
	request := httptest.NewRequest(http.MethodPost, "/change?"+DefaultCSRFFormField+"="+url.QueryEscape(token), nil)
	request.Header.Set("Cookie", cookie)
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("query token status = %d, want 403", recorder.Code)
	}
}

func TestCSRFAcceptsMultipartFormToken(t *testing.T) {
	kernel := newCSRFKernel(CSRFConfig{})
	token, cookie := csrfForm(t, kernel, "")
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField(DefaultCSRFFormField, token); err != nil {
		t.Fatalf("WriteField: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	request := httptest.NewRequest(http.MethodPost, "/change", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Cookie", cookie)
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("multipart status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}
