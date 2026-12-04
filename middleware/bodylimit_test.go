package middleware

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Toolifya/bracket/http"
)

func bodyLimitKernel(limit int64, handler http.HandlerFunc) *http.Kernel {
	router := http.NewRouter()
	router.Post("/", handler)
	kernel := http.NewKernel(router)
	kernel.Use(BodyLimit(limit))
	return kernel
}

func echoBody(c *http.Context) error {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	return c.String(http.StatusOK, "%s", body)
}

func TestBodyLimitAllowsBodyAtLimit(t *testing.T) {
	kernel := bodyLimitKernel(8, echoBody)
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("12345678")))

	if recorder.Code != http.StatusOK || recorder.Body.String() != "12345678" {
		t.Fatalf("response = %d %q, want 200 %q", recorder.Code, recorder.Body.String(), "12345678")
	}
}

func TestBodyLimitRejectsContentLength(t *testing.T) {
	called := false
	kernel := bodyLimitKernel(8, func(c *http.Context) error {
		called = true
		return c.NoContent(http.StatusNoContent)
	})
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("123456789")))

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusRequestEntityTooLarge)
	}
	if called {
		t.Fatal("handler ran for an oversized request")
	}
	if !strings.Contains(recorder.Body.String(), "request body is too large") {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestBodyLimitRejectsUnknownLength(t *testing.T) {
	kernel := bodyLimitKernel(8, echoBody)
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("123456789"))
	request.ContentLength = -1
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestBodyLimitRejectsSpoofedContentLength(t *testing.T) {
	kernel := bodyLimitKernel(8, echoBody)
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("123456789"))
	request.ContentLength = 1
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestBodyLimitAllowsUnknownLengthAtLimit(t *testing.T) {
	kernel := bodyLimitKernel(8, echoBody)
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("12345678"))
	request.ContentLength = -1
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || recorder.Body.String() != "12345678" {
		t.Fatalf("response = %d %q, want 200 %q", recorder.Code, recorder.Body.String(), "12345678")
	}
}

func TestBodyLimitAppliesToBindJSON(t *testing.T) {
	kernel := bodyLimitKernel(8, func(c *http.Context) error {
		var input struct {
			Name string `json:"name"`
		}
		if err := c.BindJSON(&input); err != nil {
			return err
		}
		return c.JSON(http.StatusOK, input)
	})
	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"bracket"}`))
	request.ContentLength = -1
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestBodyLimitDisabledForNonPositive(t *testing.T) {
	for _, limit := range []int64{0, -1} {
		kernel := bodyLimitKernel(limit, echoBody)
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader("123456789")))

		if recorder.Code != http.StatusOK || recorder.Body.String() != "123456789" {
			t.Fatalf("limit %d: response = %d %q, want 200 %q", limit, recorder.Code, recorder.Body.String(), "123456789")
		}
	}
}

func TestBodyLimitWithoutBody(t *testing.T) {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error {
		return c.NoContent(http.StatusNoContent)
	})
	kernel := http.NewKernel(router)
	kernel.Use(BodyLimit(1))

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
}

type closeTrackingBody struct {
	reader io.Reader
	closed bool
}

func (b *closeTrackingBody) Read(p []byte) (int, error) {
	return b.reader.Read(p)
}

func (b *closeTrackingBody) Close() error {
	b.closed = true
	return nil
}

func TestBodyLimitForwardsClose(t *testing.T) {
	body := &closeTrackingBody{reader: strings.NewReader("body")}
	router := http.NewRouter()
	router.Post("/", func(c *http.Context) error {
		return c.Request.Body.Close()
	})
	kernel := http.NewKernel(router)
	kernel.Use(BodyLimit(10))

	request := httptest.NewRequest(http.MethodPost, "/", nil)
	request.Body = body
	request.ContentLength = 4
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)

	if !body.closed {
		t.Fatal("limited body did not forward Close")
	}
}

func TestBodyLimitNilContext(t *testing.T) {
	err := BodyLimit(1)(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}
