package middleware

import (
	"time"

	"github.com/Toolifya/bracket/auth"
	"github.com/Toolifya/bracket/http"
)

// SignedURLConfig configures SignedURLWith.
type SignedURLConfig struct {
	// Secret is the HMAC key shared with auth.SignURL. Required.
	Secret []byte
	// Now overrides the clock used for expiry checks. It defaults to time.Now
	// and exists for deterministic tests.
	Now func() time.Time
}

// SignedURL requires a valid auth.SignURL signature on each request. Apply it
// to a media group so files are reachable only through signed, expiring URLs.
// Requests with a missing, tampered or expired signature get 403.
func SignedURL(secret []byte) http.Middleware {
	return SignedURLWith(SignedURLConfig{Secret: secret})
}

// SignedURLWith returns SignedURL with custom configuration.
func SignedURLWith(config SignedURLConfig) http.Middleware {
	secret := append([]byte(nil), config.Secret...)
	now := config.Now
	if now == nil {
		now = time.Now
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil || c.Request.URL == nil {
				return http.Internal("middleware: request context is missing")
			}
			if len(secret) == 0 {
				return http.Internal("middleware: signed URL secret is empty")
			}
			if err := auth.VerifyURLAt(c.Request.URL.RequestURI(), secret, now()); err != nil {
				return http.Forbidden("signed URL is invalid or expired").With(err)
			}
			return next(c)
		}
	}
}
