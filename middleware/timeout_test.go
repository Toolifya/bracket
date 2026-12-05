package middleware

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

func TestTimeoutAttachesDeadline(t *testing.T) {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error {
		if _, ok := c.Request.Context().Deadline(); !ok {
			return http.Internal("missing deadline")
		}
		return c.String(http.StatusOK, "ok")
	})
	kernel := http.NewKernel(router)
	kernel.Use(Timeout(time.Second))

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}

func TestTimeoutMapsDeadlineExceeded(t *testing.T) {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error {
		<-c.Request.Context().Done()
		return c.Request.Context().Err()
	})
	kernel := http.NewKernel(router)
	kernel.Use(Timeout(5 * time.Millisecond))

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
	if !strings.Contains(recorder.Body.String(), "Gateway Timeout") {
		t.Errorf("body = %q", recorder.Body.String())
	}
	if strings.Contains(recorder.Body.String(), "request timed out") {
		t.Errorf("body leaked internal detail: %q", recorder.Body.String())
	}
}

func TestTimeoutDisabled(t *testing.T) {
	router := http.NewRouter()
	router.Get("/", func(c *http.Context) error {
		if _, ok := c.Request.Context().Deadline(); ok {
			return http.Internal("unexpected deadline")
		}
		return c.String(http.StatusOK, "ok")
	})
	kernel := http.NewKernel(router)
	kernel.Use(Timeout(0))

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d", recorder.Code)
	}
}

func TestTimeoutNilContext(t *testing.T) {
	err := Timeout(time.Second)(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}

func TestDeadlineExceededMapsToGatewayTimeout(t *testing.T) {
	err := context.DeadlineExceeded
	converted := http.AsError(err)
	if converted == nil || converted.Status != http.StatusGatewayTimeout {
		t.Fatalf("AsError = %+v", converted)
	}
}
