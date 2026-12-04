package middleware

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Toolifya/bracket/auth"
	"github.com/Toolifya/bracket/http"
)

func signedURLKernel(secret []byte, now func() time.Time, handler http.HandlerFunc) *http.Kernel {
	router := http.NewRouter()
	group := router.Group("/media", SignedURLWith(SignedURLConfig{Secret: secret, Now: now}))
	group.Get("/{path...}", handler)
	return http.NewKernel(router)
}

func TestSignedURLAllowsValidSignature(t *testing.T) {
	secret := []byte("secret")
	signed, err := auth.SignURL("/media/ep1.mp4", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	kernel := signedURLKernel(secret, nil, func(c *http.Context) error {
		return c.String(http.StatusOK, "%s", c.Param("path"))
	})

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, signed, nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "ep1.mp4" {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestSignedURLAllowsQueryParameters(t *testing.T) {
	secret := []byte("secret")
	signed, err := auth.SignURL("/media/ep1.mp4?quality=720", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	kernel := signedURLKernel(secret, nil, func(c *http.Context) error {
		return c.String(http.StatusOK, "%s", c.Request.URL.Query().Get("quality"))
	})

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, signed, nil))
	if recorder.Code != http.StatusOK || recorder.Body.String() != "720" {
		t.Fatalf("response = %d %q", recorder.Code, recorder.Body.String())
	}
}

func TestSignedURLRejectsMissingAndTampered(t *testing.T) {
	secret := []byte("secret")
	kernel := signedURLKernel(secret, nil, func(c *http.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	for _, target := range []string{
		"/media/ep1.mp4",
		"/media/ep1.mp4?exp=9999999999",
	} {
		recorder := httptest.NewRecorder()
		kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, target, nil))
		if recorder.Code != http.StatusForbidden {
			t.Fatalf("%s status = %d, want 403", target, recorder.Code)
		}
	}

	signed, err := auth.SignURL("/media/ep1.mp4", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(signed, "ep1", "ep2", 1)
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, tampered, nil))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("tampered status = %d, want 403", recorder.Code)
	}
}

func TestSignedURLRejectsExpired(t *testing.T) {
	secret := []byte("secret")
	signed, err := auth.SignURL("/media/ep1.mp4", secret, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	kernel := signedURLKernel(secret, func() time.Time {
		return time.Now().Add(2 * time.Minute)
	}, func(c *http.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, signed, nil))
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expired status = %d, want 403", recorder.Code)
	}
}

func TestSignedURLWithoutExpiry(t *testing.T) {
	secret := []byte("secret")
	signed, err := auth.SignURL("/media/ep1.mp4", secret, 0)
	if err != nil {
		t.Fatal(err)
	}
	kernel := signedURLKernel(secret, func() time.Time {
		return time.Now().Add(100 * 365 * 24 * time.Hour)
	}, func(c *http.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, signed, nil))
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", recorder.Code)
	}
}

func TestSignedURLEmptySecret(t *testing.T) {
	kernel := signedURLKernel(nil, nil, func(c *http.Context) error {
		return c.NoContent(http.StatusNoContent)
	})
	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/media/ep1.mp4", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", recorder.Code)
	}
}

func TestSignedURLNilContext(t *testing.T) {
	err := SignedURL([]byte("secret"))(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}
