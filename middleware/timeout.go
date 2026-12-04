package middleware

import (
	"context"
	"time"

	"github.com/Toolifya/bracket/http"
)

// Timeout attaches a context deadline to each request. Handlers and downstream
// calls (database, HTTP clients) must honor the context; the middleware does
// not forcibly stop a handler that ignores it. A handler returning
// context.DeadlineExceeded is mapped to 504 by the default error handler.
func Timeout(duration time.Duration) http.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil {
				return http.Internal("middleware: request context is missing")
			}
			if duration <= 0 {
				return next(c)
			}
			ctx, cancel := context.WithTimeout(c.Request.Context(), duration)
			defer cancel()
			c.Request = c.Request.WithContext(ctx)
			return next(c)
		}
	}
}
