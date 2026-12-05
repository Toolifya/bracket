package http

import (
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
)

func newTestKernel() *Kernel {
	kernel := NewKernel(NewRouter())
	kernel.SetLogger(slog.New(slog.NewTextHandler(io.Discard, nil)))
	return kernel
}

func perform(kernel *Kernel, method, target, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, strings.NewReader(body))
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, request)
	return recorder
}

func TestKernelRouting(t *testing.T) {
	kernel := newTestKernel()
	kernel.Router().Get("/hello", func(c *Context) error {
		return c.JSON(StatusOK, map[string]string{"message": "hello"})
	})
	kernel.Router().Get("/users/{id}", func(c *Context) error {
		return c.JSON(StatusOK, map[string]string{"id": c.Param("id")})
	})

	recorder := perform(kernel, MethodGet, "/hello", "")
	if recorder.Code != StatusOK || !strings.Contains(recorder.Body.String(), `"hello"`) {
		t.Fatalf("GET /hello = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = perform(kernel, MethodGet, "/users/42", "")
	if recorder.Code != StatusOK || !strings.Contains(recorder.Body.String(), `"42"`) {
		t.Fatalf("GET /users/42 = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = perform(kernel, MethodHead, "/hello", "")
	if recorder.Code != StatusOK {
		t.Fatalf("HEAD /hello = %d", recorder.Code)
	}

	recorder = perform(kernel, MethodGet, "/missing", "")
	if recorder.Code != StatusNotFound {
		t.Fatalf("GET /missing = %d", recorder.Code)
	}

	recorder = perform(kernel, MethodPost, "/hello", "")
	if recorder.Code != StatusMethodNotAllowed {
		t.Fatalf("POST /hello = %d", recorder.Code)
	}
	if got := recorder.Header().Get("Allow"); got != "GET, HEAD" {
		t.Errorf("Allow = %q", got)
	}
}

func TestKernelHandlerErrors(t *testing.T) {
	kernel := newTestKernel()
	kernel.Router().Get("/bad", func(*Context) error {
		return BadRequest("bad input")
	})
	kernel.Router().Get("/fail", func(*Context) error {
		return errors.New("secret database detail")
	})
	kernel.Router().Get("/panic", func(*Context) error {
		panic("boom")
	})
	kernel.Router().Get("/partial", func(c *Context) error {
		if err := c.String(StatusOK, "partial"); err != nil {
			return err
		}
		return errors.New("too late")
	})

	recorder := perform(kernel, MethodGet, "/bad", "")
	if recorder.Code != StatusBadRequest || !strings.Contains(recorder.Body.String(), "bad input") {
		t.Errorf("GET /bad = %d %q", recorder.Code, recorder.Body.String())
	}

	recorder = perform(kernel, MethodGet, "/fail", "")
	if recorder.Code != StatusInternalServerError {
		t.Errorf("GET /fail = %d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "secret") {
		t.Errorf("internal error leaked: %q", recorder.Body.String())
	}

	recorder = perform(kernel, MethodGet, "/panic", "")
	if recorder.Code != StatusInternalServerError {
		t.Errorf("GET /panic = %d", recorder.Code)
	}

	recorder = perform(kernel, MethodGet, "/partial", "")
	if recorder.Code != StatusOK || recorder.Body.String() != "partial" {
		t.Errorf("GET /partial = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestKernelGlobalMiddlewareCoversNotFound(t *testing.T) {
	kernel := newTestKernel()
	kernel.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			c.Writer.Header().Set("X-Trace", "abc")
			return next(c)
		}
	})

	recorder := perform(kernel, MethodGet, "/missing", "")
	if recorder.Code != StatusNotFound {
		t.Fatalf("status = %d", recorder.Code)
	}
	if got := recorder.Header().Get("X-Trace"); got != "abc" {
		t.Errorf("X-Trace = %q", got)
	}
}

func TestKernelMiddlewareError(t *testing.T) {
	kernel := newTestKernel()
	kernel.Use(func(HandlerFunc) HandlerFunc {
		return func(*Context) error {
			return Forbidden("blocked")
		}
	})

	recorder := perform(kernel, MethodGet, "/anything", "")
	if recorder.Code != StatusForbidden {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestKernelCustomErrorHandler(t *testing.T) {
	kernel := newTestKernel()
	kernel.SetErrorHandler(func(c *Context, err error) {
		_ = c.String(418, "custom")
	})
	kernel.Router().Get("/bad", func(*Context) error {
		return BadRequest("bad")
	})

	recorder := perform(kernel, MethodGet, "/bad", "")
	if recorder.Code != 418 || recorder.Body.String() != "custom" {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestKernelContextLocals(t *testing.T) {
	kernel := newTestKernel()
	kernel.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			c.Set("user", "ada")
			return next(c)
		}
	})
	kernel.Router().Get("/me", func(c *Context) error {
		return c.String(StatusOK, "%s", c.Get("user"))
	})

	recorder := perform(kernel, MethodGet, "/me", "")
	if recorder.Body.String() != "ada" {
		t.Fatalf("body = %q", recorder.Body.String())
	}
}

func TestKernelUseInvalidatesCachedChain(t *testing.T) {
	kernel := newTestKernel()
	kernel.Router().Get("/health", func(*Context) error { return nil })

	if recorder := perform(kernel, MethodGet, "/health", ""); recorder.Code != StatusOK {
		t.Fatalf("first status = %d", recorder.Code)
	}

	ran := false
	kernel.Use(func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			ran = true
			return next(c)
		}
	})

	if recorder := perform(kernel, MethodGet, "/health", ""); recorder.Code != StatusOK {
		t.Fatalf("second status = %d", recorder.Code)
	}
	if !ran {
		t.Fatal("middleware added after the first request did not run")
	}
}
