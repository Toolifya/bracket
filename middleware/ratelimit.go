package middleware

import (
	"context"
	"errors"
	"math"
	"net"
	stdhttp "net/http"
	"strconv"
	"time"

	"github.com/Toolifya/bracket/http"
)

const (
	defaultRateLimitEntries = 10000
	rateLimitLimitHeader    = "X-RateLimit-Limit"
	rateLimitRemainHeader   = "X-RateLimit-Remaining"
)

// ErrInvalidRateLimit is returned for a missing limit, window or negative
// MaxEntries.
var ErrInvalidRateLimit = errors.New("middleware: invalid rate limit config")

// ErrNilRateLimitStore is returned when a limiter is configured without a
// store.
var ErrNilRateLimitStore = errors.New("middleware: nil rate limit store")

// ErrRateLimitStoreFull is returned by a store that cannot accept a new key
// because its capacity is exhausted. The limiter treats it as a denial.
var ErrRateLimitStoreFull = errors.New("middleware: rate limit store is full")

// RateLimitStore persists fixed-window counters. Implementations must be safe
// for concurrent use. Supply a shared store (for example SQLRateLimitStore) to
// enforce one limit across multiple processes.
type RateLimitStore interface {
	// Increment records one hit for key and returns the count including this
	// hit plus the window reset time. When now is at or past the current reset
	// a new window starts.
	Increment(ctx context.Context, key string, now time.Time, window time.Duration) (count int, reset time.Time, err error)
}

// RateLimitConfig configures a RateLimiter.
type RateLimitConfig struct {
	// Limit is the maximum number of requests allowed per key and window.
	Limit int
	// Window is the fixed window duration.
	Window time.Duration
	// Key identifies a client. Nil uses ClientIPKey.
	Key func(*http.Context) string
	// MaxEntries bounds the default in-memory key count. Zero uses 10000. It
	// is ignored when a custom RateLimitStore is supplied.
	MaxEntries int
}

// RateLimiter is a concurrency-safe, fixed-window limiter backed by a
// RateLimitStore.
type RateLimiter struct {
	limit  int
	window time.Duration
	key    func(*http.Context) string
	store  RateLimitStore
	now    func() time.Time
}

// NewRateLimiter validates config and creates a limiter with an in-memory
// store.
func NewRateLimiter(config RateLimitConfig) (*RateLimiter, error) {
	return NewRateLimiterWithStore(config, NewMemoryRateLimitStore(config.MaxEntries))
}

// NewRateLimiterWithStore creates a limiter backed by store. This is the entry
// point for a shared (for example SQL) store used by multiple processes.
func NewRateLimiterWithStore(config RateLimitConfig, store RateLimitStore) (*RateLimiter, error) {
	if config.Limit <= 0 || config.Window <= 0 || config.MaxEntries < 0 {
		return nil, ErrInvalidRateLimit
	}
	if store == nil {
		return nil, ErrNilRateLimitStore
	}
	key := config.Key
	if key == nil {
		key = ClientIPKey
	}
	return &RateLimiter{
		limit:  config.Limit,
		window: config.Window,
		key:    key,
		store:  store,
		now:    time.Now,
	}, nil
}

// ClientIPKey returns the host from RemoteAddr without trusting
// X-Forwarded-For. Configure a trusted proxy-aware Key when deployed behind
// a reverse proxy.
func ClientIPKey(c *http.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	if host, _, err := net.SplitHostPort(c.Request.RemoteAddr); err == nil && host != "" {
		return host
	}
	return c.Request.RemoteAddr
}

// Allow records one request for key. It returns whether the request is
// allowed, the remaining quota and the time until the window resets. Store
// errors are treated as a denial.
func (l *RateLimiter) Allow(key string) (bool, int, time.Duration) {
	allowed, remaining, reset, _ := l.AllowContext(context.Background(), key)
	return allowed, remaining, reset
}

// AllowContext is Allow with a request context. It returns a store error so
// callers can distinguish a backend failure from a normal denial.
func (l *RateLimiter) AllowContext(ctx context.Context, key string) (bool, int, time.Duration, error) {
	if l == nil {
		return false, 0, 0, nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if key == "" {
		key = "unknown"
	}
	now := l.now()
	count, reset, err := l.store.Increment(ctx, key, now, l.window)
	if err != nil {
		if errors.Is(err, ErrRateLimitStoreFull) {
			return false, 0, l.window, nil
		}
		return false, 0, 0, err
	}
	remaining := l.limit - count
	if remaining < 0 {
		remaining = 0
	}
	until := reset.Sub(now)
	if until < 0 {
		until = 0
	}
	return count <= l.limit, remaining, until, nil
}

// Middleware enforces the limiter and sets RateLimit and Retry-After headers.
func (l *RateLimiter) Middleware() http.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if l == nil {
				return http.Internal("middleware: nil rate limiter")
			}
			if c == nil || c.Request == nil || c.Writer == nil {
				return http.Internal("middleware: request context is missing")
			}
			key := ""
			if l.key != nil {
				key = l.key(c)
			}
			allowed, remaining, reset, err := l.AllowContext(c.Request.Context(), key)
			if err != nil {
				return http.Internal("middleware: rate limit store failed").With(err)
			}
			c.Writer.Header().Set(rateLimitLimitHeader, strconv.Itoa(l.limit))
			c.Writer.Header().Set(rateLimitRemainHeader, strconv.Itoa(remaining))
			if !allowed {
				seconds := int(math.Ceil(reset.Seconds()))
				if seconds < 1 {
					seconds = 1
				}
				c.Writer.Header().Set("Retry-After", strconv.Itoa(seconds))
				return http.NewError(stdhttp.StatusTooManyRequests, "too many requests")
			}
			return next(c)
		}
	}
}
