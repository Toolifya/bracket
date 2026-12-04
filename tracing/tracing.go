// Package tracing implements W3C Trace Context propagation with no external
// dependencies. It parses and generates "traceparent" headers and exposes the
// current span through context.Context.
package tracing

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"

	"github.com/Toolifya/bracket/http"
)

// TraceparentHeader is the W3C trace context request header.
const TraceparentHeader = "Traceparent"

// DefaultResponseHeader is the response header carrying the trace id.
const DefaultResponseHeader = "X-Trace-ID"

// ErrInvalidSpanContext is returned when a span context cannot be generated or
// formatted.
var ErrInvalidSpanContext = errors.New("tracing: invalid span context")

// SpanContext is one W3C trace/span pair.
type SpanContext struct {
	TraceID string
	SpanID  string
	Sampled bool
}

// IsValid reports whether both identifiers are non-zero lowercase hex values
// of the expected length.
func (s SpanContext) IsValid() bool {
	return validHex(s.TraceID, 32) && !isZero(s.TraceID) &&
		validHex(s.SpanID, 16) && !isZero(s.SpanID)
}

// Header formats the span as a W3C traceparent value. It returns an empty
// string for an invalid span.
func (s SpanContext) Header() string {
	if !s.IsValid() {
		return ""
	}
	flags := "00"
	if s.Sampled {
		flags = "01"
	}
	return "00-" + s.TraceID + "-" + s.SpanID + "-" + flags
}

// Parse validates a traceparent header. It returns false for any malformed
// value, including unsupported versions, zero identifiers and bad flags.
func Parse(header string) (SpanContext, bool) {
	parts := strings.Split(strings.TrimSpace(header), "-")
	if len(parts) != 4 || parts[0] != "00" {
		return SpanContext{}, false
	}
	traceID := strings.ToLower(parts[1])
	spanID := strings.ToLower(parts[2])
	if !validHex(traceID, 32) || isZero(traceID) {
		return SpanContext{}, false
	}
	if !validHex(spanID, 16) || isZero(spanID) {
		return SpanContext{}, false
	}
	flags, err := strconv.ParseUint(parts[3], 16, 8)
	if err != nil {
		return SpanContext{}, false
	}
	return SpanContext{TraceID: traceID, SpanID: spanID, Sampled: flags&1 == 1}, true
}

// New starts a new trace and span.
func New() (SpanContext, error) {
	traceID, err := randomID(16)
	if err != nil {
		return SpanContext{}, err
	}
	spanID, err := randomID(8)
	if err != nil {
		return SpanContext{}, err
	}
	return SpanContext{TraceID: traceID, SpanID: spanID, Sampled: true}, nil
}

// NewSpan continues parent's trace with a fresh span id and the same sampling
// decision.
func NewSpan(parent SpanContext) (SpanContext, error) {
	if !parent.IsValid() {
		return SpanContext{}, ErrInvalidSpanContext
	}
	spanID, err := randomID(8)
	if err != nil {
		return SpanContext{}, err
	}
	return SpanContext{TraceID: parent.TraceID, SpanID: spanID, Sampled: parent.Sampled}, nil
}

// WithContext stores span in ctx.
func WithContext(ctx context.Context, span SpanContext) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, spanKey{}, span)
}

// FromContext returns the span stored by Middleware or WithContext.
func FromContext(ctx context.Context) (SpanContext, bool) {
	if ctx == nil {
		return SpanContext{}, false
	}
	span, ok := ctx.Value(spanKey{}).(SpanContext)
	return span, ok && span.IsValid()
}

// Config configures Middleware.
type Config struct {
	// ResponseHeader is set to the trace id. Empty uses DefaultResponseHeader.
	// An empty string disables the response header.
	ResponseHeader *string
}

// Middleware continues an incoming trace or starts a new one, stores the span
// in the request context and writes the trace id to the response header.
func Middleware() http.Middleware {
	return MiddlewareWith(Config{})
}

// MiddlewareWith is Middleware with explicit configuration.
func MiddlewareWith(config Config) http.Middleware {
	header := DefaultResponseHeader
	if config.ResponseHeader != nil {
		header = *config.ResponseHeader
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil {
				return http.Internal("tracing: request context is missing")
			}

			var (
				span SpanContext
				err  error
			)
			if parent, ok := Parse(c.Request.Header.Get(TraceparentHeader)); ok {
				span, err = NewSpan(parent)
			} else {
				span, err = New()
			}
			if err != nil {
				return http.Internal("tracing: generate span").With(err)
			}

			c.Request = c.Request.WithContext(WithContext(c.Request.Context(), span))
			if header != "" && c.Writer != nil {
				c.Writer.Header().Set(header, span.TraceID)
			}
			return next(c)
		}
	}
}

type spanKey struct{}

func randomID(bytes int) (string, error) {
	buffer := make([]byte, bytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return hex.EncodeToString(buffer), nil
}

func validHex(value string, length int) bool {
	if len(value) != length {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if !(character >= '0' && character <= '9') && !(character >= 'a' && character <= 'f') {
			return false
		}
	}
	return true
}

func isZero(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] != '0' {
			return false
		}
	}
	return true
}
