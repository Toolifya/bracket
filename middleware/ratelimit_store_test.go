package middleware

import (
	"context"
	"errors"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Toolifya/bracket/http"
)

type failingStore struct{ err error }

func (s failingStore) Increment(context.Context, string, time.Time, time.Duration) (int, time.Time, error) {
	return 0, time.Time{}, s.err
}

type fullStore struct{}

func (fullStore) Increment(context.Context, string, time.Time, time.Duration) (int, time.Time, error) {
	return 0, time.Time{}, ErrRateLimitStoreFull
}

func TestNewRateLimiterWithStoreValidation(t *testing.T) {
	if _, err := NewRateLimiterWithStore(RateLimitConfig{Limit: 1, Window: time.Minute}, nil); !errors.Is(err, ErrNilRateLimitStore) {
		t.Fatalf("nil store error = %v", err)
	}
	if _, err := NewRateLimiterWithStore(RateLimitConfig{Limit: 0, Window: time.Minute}, NewMemoryRateLimitStore(0)); !errors.Is(err, ErrInvalidRateLimit) {
		t.Fatalf("invalid limit error = %v", err)
	}
}

func TestMemoryRateLimitStoreErrors(t *testing.T) {
	var nilStore *MemoryRateLimitStore
	if _, _, err := nilStore.Increment(context.Background(), "k", time.Now(), time.Minute); !errors.Is(err, ErrNilRateLimitStore) {
		t.Fatalf("nil store = %v", err)
	}

	store := NewMemoryRateLimitStore(0)
	if _, _, err := store.Increment(context.Background(), "k", time.Now(), 0); !errors.Is(err, ErrInvalidRateLimit) {
		t.Fatalf("zero window = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := store.Increment(ctx, "k", time.Now(), time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled ctx = %v", err)
	}
}

func TestMemoryRateLimitStoreFull(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	store := NewMemoryRateLimitStore(1)
	if _, _, err := store.Increment(context.Background(), "first", now, time.Minute); err != nil {
		t.Fatalf("first = %v", err)
	}
	if _, _, err := store.Increment(context.Background(), "second", now, time.Minute); !errors.Is(err, ErrRateLimitStoreFull) {
		t.Fatalf("second = %v, want ErrRateLimitStoreFull", err)
	}
	if _, _, err := store.Increment(context.Background(), "second", now.Add(time.Minute), time.Minute); err != nil {
		t.Fatalf("after expiry = %v", err)
	}
}

func TestRateLimiterStoreFullDenies(t *testing.T) {
	limiter, err := NewRateLimiterWithStore(RateLimitConfig{Limit: 5, Window: time.Minute}, fullStore{})
	if err != nil {
		t.Fatal(err)
	}
	allowed, remaining, reset, err := limiter.AllowContext(context.Background(), "k")
	if err != nil {
		t.Fatalf("error = %v", err)
	}
	if allowed || remaining != 0 || reset != time.Minute {
		t.Fatalf("allowed=%v remaining=%d reset=%v", allowed, remaining, reset)
	}
}

func TestRateLimiterStoreError(t *testing.T) {
	sentinel := errors.New("store down")
	limiter, err := NewRateLimiterWithStore(RateLimitConfig{Limit: 5, Window: time.Minute}, failingStore{err: sentinel})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := limiter.AllowContext(context.Background(), "k"); !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want sentinel", err)
	}
	if allowed, _, _ := limiter.Allow("k"); allowed {
		t.Fatal("Allow should deny on store error")
	}
}

func TestRateLimiterStoreErrorMiddleware(t *testing.T) {
	limiter, err := NewRateLimiterWithStore(RateLimitConfig{Limit: 5, Window: time.Minute}, failingStore{err: errors.New("boom")})
	if err != nil {
		t.Fatal(err)
	}
	router := http.NewRouter()
	router.Get("/ok", func(c *http.Context) error { return c.String(http.StatusOK, "ok") })
	kernel := http.NewKernel(router)
	kernel.Use(limiter.Middleware())

	recorder := httptest.NewRecorder()
	kernel.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, body = %q", recorder.Code, recorder.Body.String())
	}
}
