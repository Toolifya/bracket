// Package middleware contains standard-library-only middleware for Bracket.
package middleware

import (
	"log/slog"
	"time"

	"github.com/Toolifya/bracket/http"
)

// Logger returns a middleware that logs every request with slog.Default.
func Logger() http.Middleware {
	return LoggerWith(slog.Default())
}

// LoggerWith returns a logger middleware using a custom slog logger.
func LoggerWith(logger *slog.Logger) http.Middleware {
	if logger == nil {
		logger = slog.Default()
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			start := time.Now()
			err := next(c)
			elapsed := time.Since(start)

			status := c.Writer.Status()
			if err != nil {
				status = http.AsError(err).Status
			}

			attrs := []any{
				"method", c.Request.Method,
				"path", c.Request.URL.Path,
				"status", status,
				"bytes", c.Writer.Bytes(),
				"duration", elapsed,
			}
			if err != nil {
				attrs = append(attrs, "error", err)
			}
			if requestID := RequestIDFrom(c); requestID != "" {
				attrs = append(attrs, "request_id", requestID)
			}

			switch {
			case status >= 500:
				logger.Error("http request", attrs...)
			case status >= 400:
				logger.Warn("http request", attrs...)
			default:
				logger.Info("http request", attrs...)
			}
			return err
		}
	}
}
