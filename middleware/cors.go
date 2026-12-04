package middleware

import (
	"errors"
	stdhttp "net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Toolifya/bracket/http"
)

const (
	corsOriginHeader         = "Access-Control-Allow-Origin"
	corsMethodsHeader        = "Access-Control-Allow-Methods"
	corsHeadersHeader        = "Access-Control-Allow-Headers"
	corsExposeHeader         = "Access-Control-Expose-Headers"
	corsCredentialsHeader    = "Access-Control-Allow-Credentials"
	corsMaxAgeHeader         = "Access-Control-Max-Age"
	corsRequestMethodHeader  = "Access-Control-Request-Method"
	corsRequestHeadersHeader = "Access-Control-Request-Headers"
	corsMaxAge               = 24 * time.Hour
	corsOriginLimit          = 2048
)

var defaultCORSMethods = []string{"GET", "HEAD", "POST"}

// ErrInvalidCORS is returned for missing or unsafe CORS configuration.
var ErrInvalidCORS = errors.New("middleware: invalid CORS config")

// CORSConfig configures NewCORS. At least one allowed origin or
// AllowOriginFunc is required; a silent wildcard default is never used.
type CORSConfig struct {
	// AllowedOrigins contains exact origins such as https://example.com or
	// the single wildcard "*".
	AllowedOrigins []string
	// AllowedMethods defaults to GET, HEAD and POST.
	AllowedMethods []string
	// AllowedHeaders lists request header names permitted in preflight.
	AllowedHeaders []string
	// ExposedHeaders lists response headers readable by browsers.
	ExposedHeaders []string
	// AllowCredentials sends Access-Control-Allow-Credentials. It cannot be
	// combined with a wildcard origin.
	AllowCredentials bool
	// MaxAge controls Access-Control-Max-Age. Zero omits the header and the
	// value is capped at 24 hours.
	MaxAge time.Duration
	// AllowOriginFunc adds dynamic exact-origin matching. It is evaluated
	// only after static origins and receives the trimmed Origin value.
	AllowOriginFunc func(origin string) bool
}

// CORS answers preflight requests and annotates actual cross-origin
// responses. It never blocks a simple request for a disallowed origin; it
// only omits CORS headers so browsers enforce the policy.
type CORS struct {
	allowAll         bool
	origins          []string
	allowOrigin      func(string) bool
	methods          []string
	methodSet        map[string]struct{}
	headers          []string
	headerSet        map[string]struct{}
	exposed          []string
	allowCredentials bool
	maxAge           int
}

// NewCORS validates config and returns a reusable CORS middleware.
func NewCORS(config CORSConfig) (*CORS, error) {
	if config.MaxAge < 0 {
		return nil, ErrInvalidCORS
	}
	if config.AllowCredentials && containsCORSOrigin(config.AllowedOrigins, "*") {
		return nil, ErrInvalidCORS
	}

	origins := make([]string, 0, len(config.AllowedOrigins))
	seen := make(map[string]struct{}, len(config.AllowedOrigins))
	allowAll := false
	for _, raw := range config.AllowedOrigins {
		origin := normalizeCORSOrigin(strings.TrimSpace(raw))
		if origin == "" || !validCORSOrigin(origin) {
			return nil, ErrInvalidCORS
		}
		if origin == "*" {
			allowAll = true
			continue
		}
		if _, ok := seen[origin]; ok {
			continue
		}
		seen[origin] = struct{}{}
		origins = append(origins, origin)
	}
	if allowAll && len(origins) > 0 {
		return nil, ErrInvalidCORS
	}
	if !allowAll && len(origins) == 0 && config.AllowOriginFunc == nil {
		return nil, ErrInvalidCORS
	}

	methods, err := normalizeCORSMethods(config.AllowedMethods)
	if err != nil {
		return nil, err
	}
	headers, err := normalizeCORSHeaders(config.AllowedHeaders)
	if err != nil {
		return nil, err
	}
	exposed, err := normalizeCORSHeaders(config.ExposedHeaders)
	if err != nil {
		return nil, err
	}

	methodSet := make(map[string]struct{}, len(methods))
	for _, method := range methods {
		methodSet[method] = struct{}{}
	}
	headerSet := make(map[string]struct{}, len(headers))
	for _, header := range headers {
		headerSet[strings.ToLower(header)] = struct{}{}
	}
	maxAgeDuration := config.MaxAge
	if maxAgeDuration > corsMaxAge {
		maxAgeDuration = corsMaxAge
	}
	maxAge := int(maxAgeDuration / time.Second)
	if config.MaxAge > 0 && maxAge < 1 {
		maxAge = 1
	}

	return &CORS{
		allowAll:         allowAll,
		origins:          origins,
		allowOrigin:      config.AllowOriginFunc,
		methods:          methods,
		methodSet:        methodSet,
		headers:          headers,
		headerSet:        headerSet,
		exposed:          exposed,
		allowCredentials: config.AllowCredentials,
		maxAge:           maxAge,
	}, nil
}

// Middleware returns the CORS middleware.
func (c *CORS) Middleware() http.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(ctx *http.Context) error {
			if c == nil {
				return http.Internal("middleware: nil CORS")
			}
			if ctx == nil || ctx.Request == nil || ctx.Writer == nil {
				return http.Internal("middleware: request context is missing")
			}
			origin := corsRequestOrigin(ctx.Request)
			if origin == "" {
				return next(ctx)
			}

			if ctx.Request.Method == stdhttp.MethodOptions {
				requestedMethod := strings.ToUpper(strings.TrimSpace(ctx.Request.Header.Get(corsRequestMethodHeader)))
				if requestedMethod != "" {
					c.writePreflightVary(ctx.Writer.Header())
					return c.preflight(ctx, origin, requestedMethod)
				}
			}

			if !c.allowAll {
				appendVary(ctx.Writer.Header(), "Origin")
			}
			if c.allowed(origin) {
				c.writeOrigin(ctx.Writer.Header(), origin)
				c.writeExposed(ctx.Writer.Header())
			}
			return next(ctx)
		}
	}
}

func (c *CORS) preflight(ctx *http.Context, origin, requestedMethod string) error {
	if !c.allowed(origin) {
		return http.Forbidden("cors origin denied")
	}
	if _, ok := c.methodSet[requestedMethod]; !ok {
		return http.Forbidden("cors method denied")
	}
	if _, err := c.requestedHeaders(ctx.Request); err != nil {
		return err
	}

	header := ctx.Writer.Header()
	c.writeOrigin(header, origin)
	header.Set(corsMethodsHeader, strings.Join(c.methods, ", "))
	if len(c.headers) > 0 {
		header.Set(corsHeadersHeader, strings.Join(c.headers, ", "))
	}
	if c.maxAge > 0 {
		header.Set(corsMaxAgeHeader, strconv.Itoa(c.maxAge))
	}
	ctx.Writer.WriteHeader(http.StatusNoContent)
	return nil
}

func (c *CORS) requestedHeaders(request *stdhttp.Request) ([]string, error) {
	value := strings.TrimSpace(request.Header.Get(corsRequestHeadersHeader))
	if value == "" {
		return nil, nil
	}
	headers := make([]string, 0, 4)
	for _, part := range strings.Split(value, ",") {
		header := strings.TrimSpace(part)
		if header == "" || !validHTTPToken(header) {
			return nil, http.Forbidden("cors headers denied")
		}
		if _, ok := c.headerSet[strings.ToLower(header)]; !ok {
			return nil, http.Forbidden("cors headers denied")
		}
		headers = append(headers, header)
	}
	return headers, nil
}

func (c *CORS) writePreflightVary(header stdhttp.Header) {
	if !c.allowAll {
		appendVary(header, "Origin")
	}
	appendVary(header, corsRequestMethodHeader)
	appendVary(header, corsRequestHeadersHeader)
}

func (c *CORS) allowed(origin string) bool {
	if origin == "" || origin == "*" || !validCORSOrigin(origin) {
		return false
	}
	if c.allowAll {
		return true
	}
	for _, allowed := range c.origins {
		if allowed == origin {
			return true
		}
	}
	if c.allowOrigin != nil {
		return c.allowOrigin(origin)
	}
	return false
}

func (c *CORS) writeOrigin(header stdhttp.Header, origin string) {
	if c.allowAll {
		header.Set(corsOriginHeader, "*")
	} else {
		header.Set(corsOriginHeader, origin)
		appendVary(header, "Origin")
	}
	if c.allowCredentials {
		header.Set(corsCredentialsHeader, "true")
	}
}

func (c *CORS) writeExposed(header stdhttp.Header) {
	if len(c.exposed) > 0 {
		header.Set(corsExposeHeader, strings.Join(c.exposed, ", "))
	}
}

func corsRequestOrigin(request *stdhttp.Request) string {
	values := request.Header.Values("Origin")
	if len(values) != 1 {
		return ""
	}
	origin := strings.TrimSpace(values[0])
	if origin == "" || len(origin) > corsOriginLimit {
		return ""
	}
	return origin
}

func normalizeCORSOrigin(origin string) string {
	if origin == "*" || origin == "null" {
		return origin
	}
	return strings.TrimSuffix(origin, "/")
}

func validCORSOrigin(origin string) bool {
	if origin == "*" || origin == "null" {
		return true
	}
	if len(origin) > corsOriginLimit || strings.ContainsAny(origin, " \t\r\n,") {
		return false
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" || parsed.User != nil {
		return false
	}
	if parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		return false
	}
	return true
}

func containsCORSOrigin(origins []string, target string) bool {
	for _, origin := range origins {
		if strings.TrimSpace(origin) == target {
			return true
		}
	}
	return false
}

func normalizeCORSMethods(methods []string) ([]string, error) {
	if len(methods) == 0 {
		methods = defaultCORSMethods
	}
	normalized := make([]string, 0, len(methods))
	seen := make(map[string]struct{}, len(methods))
	for _, raw := range methods {
		method := strings.ToUpper(strings.TrimSpace(raw))
		if method == "*" || !validHTTPToken(method) {
			return nil, ErrInvalidCORS
		}
		if _, ok := seen[method]; ok {
			continue
		}
		seen[method] = struct{}{}
		normalized = append(normalized, method)
	}
	return normalized, nil
}

func normalizeCORSHeaders(headers []string) ([]string, error) {
	normalized := make([]string, 0, len(headers))
	seen := make(map[string]struct{}, len(headers))
	for _, raw := range headers {
		header := strings.TrimSpace(raw)
		if header == "*" || !validHTTPToken(header) {
			return nil, ErrInvalidCORS
		}
		key := strings.ToLower(header)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		normalized = append(normalized, header)
	}
	return normalized, nil
}

func validHTTPToken(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		char := value[i]
		if char <= 32 || char >= 127 {
			return false
		}
		switch char {
		case '(', ')', '<', '>', '@', ',', ';', ':', '\\', '"', '/', '[', ']', '?', '=', '{', '}':
			return false
		}
	}
	return true
}

func appendVary(header stdhttp.Header, value string) {
	for _, existing := range header.Values("Vary") {
		for _, part := range strings.Split(existing, ",") {
			trimmed := strings.TrimSpace(part)
			if trimmed == "*" || strings.EqualFold(trimmed, value) {
				return
			}
		}
	}
	header.Add("Vary", value)
}
