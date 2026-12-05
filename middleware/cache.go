package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/Toolifya/bracket/http"
)

// CacheControlConfig configures the Cache-Control response header.
type CacheControlConfig struct {
	// MaxAge is the freshness lifetime. Negative values become 0.
	MaxAge time.Duration
	// Public marks the response as cacheable by shared caches.
	Public bool
	// MustRevalidate adds must-revalidate.
	MustRevalidate bool
	// NoStore sends no-store and ignores the other fields.
	NoStore bool
}

// CacheControl sets Cache-Control before calling next.
func CacheControl(maxAge time.Duration) http.Middleware {
	return CacheControlWith(CacheControlConfig{MaxAge: maxAge})
}

// CacheControlWith is CacheControl with explicit configuration.
func CacheControlWith(config CacheControlConfig) http.Middleware {
	value := cacheControlValue(config)
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Writer == nil {
				return http.Internal("middleware: request context is missing")
			}
			if value != "" {
				c.Writer.Header().Set("Cache-Control", value)
			}
			return next(c)
		}
	}
}

func cacheControlValue(config CacheControlConfig) string {
	if config.NoStore {
		return "no-store"
	}
	seconds := int64(config.MaxAge / time.Second)
	if seconds < 0 {
		seconds = 0
	}
	parts := []string{"private"}
	if config.Public {
		parts[0] = "public"
	}
	parts = append(parts, fmt.Sprintf("max-age=%d", seconds))
	if config.MustRevalidate {
		parts = append(parts, "must-revalidate")
	}
	return strings.Join(parts, ", ")
}
