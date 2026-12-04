package middleware

import (
	"strings"

	"github.com/Toolifya/bracket/http"
)

// SecurityHeaders is the set of response headers applied by SecureHeadersWith.
// Empty fields are omitted.
type SecurityHeaders struct {
	ContentSecurityPolicy string
	ContentTypeOptions    string
	FrameOptions          string
	ReferrerPolicy        string
	PermissionsPolicy     string
	HSTS                  string
}

// DefaultSecurityHeaders returns a strict baseline suitable for HTML
// applications. HSTS is intentionally empty because it requires HTTPS.
func DefaultSecurityHeaders() SecurityHeaders {
	return SecurityHeaders{
		ContentSecurityPolicy: "default-src 'self'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'",
		ContentTypeOptions:    "nosniff",
		FrameOptions:          "DENY",
		ReferrerPolicy:        "no-referrer",
		PermissionsPolicy:     "camera=(), microphone=(), geolocation=()",
	}
}

// SecureHeaders applies DefaultSecurityHeaders.
func SecureHeaders() http.Middleware {
	return SecureHeadersWith(DefaultSecurityHeaders())
}

// SecureHeadersWith applies every non-empty header. Use
// DefaultSecurityHeaders as a starting point and override individual fields.
func SecureHeadersWith(config SecurityHeaders) http.Middleware {
	headers := make(map[string]string, 6)
	addHeader(headers, "Content-Security-Policy", config.ContentSecurityPolicy)
	addHeader(headers, "X-Content-Type-Options", config.ContentTypeOptions)
	addHeader(headers, "X-Frame-Options", config.FrameOptions)
	addHeader(headers, "Referrer-Policy", config.ReferrerPolicy)
	addHeader(headers, "Permissions-Policy", config.PermissionsPolicy)
	addHeader(headers, "Strict-Transport-Security", config.HSTS)
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Writer == nil {
				return http.Internal("middleware: response writer is missing")
			}
			for name, value := range headers {
				c.Writer.Header().Set(name, value)
			}
			return next(c)
		}
	}
}

func addHeader(headers map[string]string, name, value string) {
	value = strings.TrimSpace(value)
	if value == "" || strings.ContainsAny(value, "\r\n") {
		return
	}
	headers[name] = value
}
