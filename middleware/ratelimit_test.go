package middleware

import (
	"errors"
	"net/http/httptest"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

func TestRateLimiterFixedWindow(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter, err := NewRateLimiter(RateLimitConfig{Limit: 2, Window: time.Minute})
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}
	limiter.now = func() time.Time { return now }

	if allowed, remaining, _ := limiter.Allow("client"); !allowed || remaining != 1 {
		t.Fatalf("first = %v, %d", allowed, remaining)
	}
	if allowed, remaining, _ := limiter.Allow("client"); !allowed || remaining != 0 {
		t.Fatalf("second = %v, %d", allowed, remaining)
	}
	if allowed, remaining, reset := limiter.Allow("client"); allowed || remaining != 0 || reset != time.Minute {
		t.Fatalf("third = %v, %d, %v", allowed, remaining, reset)
	}

	now = now.Add(time.Minute)
	if allowed, remaining, _ := limiter.Allow("client"); !allowed || remaining != 1 {
		t.Fatalf("after reset = %v, %d", allowed, remaining)
	}
	if allowed, _, _ := limiter.Allow("other"); !allowed {
		t.Fatal("independent key was denied")
	}
}

func TestRateLimiterBoundsEntries(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter, err := NewRateLimiter(RateLimitConfig{Limit: 1, Window: time.Minute, MaxEntries: 1})
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}
	limiter.now = func() time.Time { return now }

	if allowed, _, _ := limiter.Allow("first"); !allowed {
		t.Fatal("first key was denied")
	}
	if allowed, _, _ := limiter.Allow("second"); allowed {
		t.Fatal("capacity was not enforced")
	}

	now = now.Add(time.Minute)
	if allowed, _, _ := limiter.Allow("second"); !allowed {
		t.Fatal("expired entry was not cleaned up")
	}
}

func TestRateLimiterConcurrent(t *testing.T) {
	limiter, err := NewRateLimiter(RateLimitConfig{Limit: 50, Window: time.Minute})
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}
	var allowed atomic.Int64
	var group sync.WaitGroup
	for i := 0; i < 100; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			if ok, _, _ := limiter.Allow("shared"); ok {
				allowed.Add(1)
			}
		}()
	}
	group.Wait()
	if got := allowed.Load(); got != 50 {
		t.Fatalf("allowed = %d, want 50", got)
	}
}

func TestRateLimiterValidation(t *testing.T) {
	tests := []RateLimitConfig{
		{Limit: 0, Window: time.Minute},
		{Limit: 1, Window: 0},
		{Limit: 1, Window: time.Minute, MaxEntries: -1},
	}
	for _, config := range tests {
		if _, err := NewRateLimiter(config); !errors.Is(err, ErrInvalidRateLimit) {
			t.Errorf("config %#v error = %v", config, err)
		}
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	limiter, err := NewRateLimiter(RateLimitConfig{Limit: 1, Window: time.Minute})
	if err != nil {
		t.Fatalf("NewRateLimiter: %v", err)
	}
	router := http.NewRouter()
	router.Get("/limited", func(c *http.Context) error { return c.String(http.StatusOK, "ok") })
	kernel := http.NewKernel(router)
	kernel.Use(limiter.Middleware())

	first := httptest.NewRecorder()
	kernel.ServeHTTP(first, httptest.NewRequest(http.MethodGet, "/limited", nil))
	if first.Code != http.StatusOK {
		t.Fatalf("first status = %d", first.Code)
	}
	if got := first.Header().Get(rateLimitLimitHeader); got != "1" {
		t.Errorf("limit header = %q", got)
	}
	if got := first.Header().Get(rateLimitRemainHeader); got != "0" {
		t.Errorf("remaining header = %q", got)
	}

	second := httptest.NewRecorder()
	kernel.ServeHTTP(second, httptest.NewRequest(http.MethodGet, "/limited", nil))
	if second.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, body = %q", second.Code, second.Body.String())
	}
	if got, err := strconv.Atoi(second.Header().Get("Retry-After")); err != nil || got < 1 {
		t.Errorf("Retry-After = %q, %v", second.Header().Get("Retry-After"), err)
	}
}

func TestNilRateLimiter(t *testing.T) {
	var limiter *RateLimiter
	err := limiter.Middleware()(nil)(nil)
	if err == nil || http.AsError(err).Status != http.StatusInternalServerError {
		t.Fatalf("error = %v", err)
	}
}

func TestClientIPKey(t *testing.T) {
	tests := []struct {
		remote string
		want   string
	}{
		{"192.0.2.1:1234", "192.0.2.1"},
		{"[2001:db8::1]:443", "2001:db8::1"},
		{"192.0.2.1", "192.0.2.1"},
		{"", ""},
	}
	for _, test := range tests {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.RemoteAddr = test.remote
		got := ClientIPKey(http.NewContext(httptest.NewRecorder(), request))
		if got != test.want {
			t.Errorf("remote %q = %q, want %q", test.remote, got, test.want)
		}
	}
}
