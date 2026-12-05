package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	stdhttp "net/http"
	pathpkg "path"
	"strings"

	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/session"
)

const (
	// DefaultCSRFHeader is the default request header checked for a token.
	DefaultCSRFHeader = "X-CSRF-Token"
	// DefaultCSRFFormField is the default form field checked for a token.
	DefaultCSRFFormField = "_csrf"
	csrfTokenKey         = "bracket.csrf.token"
	csrfTokenBytes       = 32
	maxCSRFBodyBytes     = 1 << 20
)

// ErrCSRFNoSession is returned when CSRF runs without session middleware.
var ErrCSRFNoSession = errors.New("middleware: CSRF requires session middleware")

// CSRFConfig configures CSRFWith.
type CSRFConfig struct {
	Header    string
	FormField string
	// Except lists request paths that skip CSRF. An entry ending in "/*"
	// matches every path under that prefix (for example "/api/*"); other
	// entries match exactly.
	Except []string
}

// CSRF protects unsafe methods with a session-bound synchronizer token.
// Safe requests receive a token through CSRFToken; unsafe requests must
// repeat it in the configured header or form field.
func CSRF() http.Middleware { return CSRFWith(CSRFConfig{}) }

// CSRFWith returns CSRF with custom header and form field names.
func CSRFWith(config CSRFConfig) http.Middleware {
	header := strings.TrimSpace(config.Header)
	if !validHeaderName(header) {
		header = DefaultCSRFHeader
	}
	field := strings.TrimSpace(config.FormField)
	if field == "" {
		field = DefaultCSRFFormField
	}
	except := cleanCSRFExceptions(config.Except)
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil {
				return http.Internal("middleware: request context is missing")
			}
			if c.Request.URL != nil && csrfExempt(c.Request.URL.Path, except) {
				return next(c)
			}
			current := session.From(c)
			if current == nil {
				return http.Internal("middleware: CSRF requires session middleware").With(ErrCSRFNoSession)
			}

			if safeMethod(c.Request.Method) {
				token, err := ensureCSRFToken(current)
				if err != nil {
					return http.Internal("middleware: CSRF token generation failed").With(err)
				}
				c.Set(csrfTokenKey, token)
				return next(c)
			}

			expected := storedCSRFToken(current)
			provided := strings.TrimSpace(c.Request.Header.Get(header))
			if provided == "" {
				provided = formToken(c.Request, c.Writer, field)
			}
			if expected == "" || !equalToken(provided, expected) {
				return http.Forbidden("csrf token mismatch")
			}
			c.Set(csrfTokenKey, expected)
			return next(c)
		}
	}
}

// CSRFToken returns the token generated for this request by CSRF. It is safe
// to embed the value in HTML; it never contains user-controlled characters.
func CSRFToken(c *http.Context) string {
	if c == nil {
		return ""
	}
	if token, ok := c.Get(csrfTokenKey).(string); ok && token != "" {
		return token
	}
	return storedCSRFToken(session.From(c))
}

// RotateCSRFToken replaces the session token and returns the new value. Call
// it after a successful login and after Session.Regenerate.
func RotateCSRFToken(c *http.Context) (string, error) {
	current := session.From(c)
	if current == nil {
		return "", ErrCSRFNoSession
	}
	token, err := newCSRFToken()
	if err != nil {
		return "", err
	}
	current.Set(csrfTokenKey, token)
	if c != nil {
		c.Set(csrfTokenKey, token)
	}
	return token, nil
}

func cleanCSRFExceptions(patterns []string) []string {
	cleaned := make([]string, 0, len(patterns))
	for _, pattern := range patterns {
		if pattern = strings.TrimSpace(pattern); pattern != "" {
			cleaned = append(cleaned, pattern)
		}
	}
	return cleaned
}

func csrfExempt(requestPath string, patterns []string) bool {
	if requestPath == "" {
		return false
	}
	// Canonicalize exactly like the router does. Otherwise a request such as
	// "/api/../change" would be exempt here (prefix match) but dispatched to
	// "/change" by the router, silently bypassing CSRF for a protected handler.
	// The prefix check avoids allocating for already-canonical paths.
	if !strings.HasPrefix(requestPath, "/") {
		requestPath = "/" + requestPath
	}
	requestPath = pathpkg.Clean(requestPath)
	for _, pattern := range patterns {
		if strings.HasSuffix(pattern, "/*") {
			if strings.HasPrefix(requestPath, strings.TrimSuffix(pattern, "*")) {
				return true
			}
			continue
		}
		if pattern == requestPath {
			return true
		}
		if matched, err := pathpkg.Match(pattern, requestPath); err == nil && matched {
			return true
		}
	}
	return false
}

func ensureCSRFToken(current *session.Session) (string, error) {
	if token := storedCSRFToken(current); token != "" {
		return token, nil
	}
	token, err := newCSRFToken()
	if err != nil {
		return "", err
	}
	current.Set(csrfTokenKey, token)
	return token, nil
}

func storedCSRFToken(current *session.Session) string {
	if current == nil {
		return ""
	}
	token := current.String(csrfTokenKey)
	if !validCSRFToken(token) {
		return ""
	}
	return token
}

func newCSRFToken() (string, error) {
	buffer := make([]byte, csrfTokenBytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func validCSRFToken(token string) bool {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	return err == nil && len(decoded) == csrfTokenBytes
}

func equalToken(provided, expected string) bool {
	if provided == "" || len(provided) != len(expected) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) == 1
}

func safeMethod(method string) bool {
	switch method {
	case stdhttp.MethodGet, stdhttp.MethodHead, stdhttp.MethodOptions, stdhttp.MethodTrace:
		return true
	default:
		return false
	}
}

// formToken reads only request bodies whose content type is a form. Query
// parameters are never accepted because tokens leak through URLs and logs.
func formToken(request *stdhttp.Request, writer stdhttp.ResponseWriter, field string) string {
	if request == nil {
		return ""
	}
	contentType := strings.ToLower(strings.TrimSpace(request.Header.Get("Content-Type")))
	switch {
	case strings.HasPrefix(contentType, "multipart/form-data"):
		if request.MultipartForm == nil {
			if request.Body == nil {
				return ""
			}
			request.Body = stdhttp.MaxBytesReader(writer, request.Body, maxCSRFBodyBytes)
			if err := request.ParseMultipartForm(maxCSRFBodyBytes); err != nil {
				return ""
			}
		}
		if request.MultipartForm == nil {
			return ""
		}
		values := request.MultipartForm.Value[field]
		if len(values) == 0 {
			return ""
		}
		return strings.TrimSpace(values[0])
	case strings.HasPrefix(contentType, "application/x-www-form-urlencoded"):
		if request.Body != nil {
			request.Body = stdhttp.MaxBytesReader(writer, request.Body, maxCSRFBodyBytes)
		}
		if err := request.ParseForm(); err != nil {
			return ""
		}
		return strings.TrimSpace(request.PostForm.Get(field))
	default:
		return ""
	}
}
