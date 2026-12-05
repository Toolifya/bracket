package middleware

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"sync"

	"github.com/Toolifya/bracket/http"
)

const (
	// DefaultRequestIDHeader is the response header used by RequestID.
	DefaultRequestIDHeader = "X-Request-ID"
	requestIDKey           = "bracket.request_id"
	requestIDBytes         = 16
	minRequestIDLength     = 8
	maxRequestIDLength     = 128
)

// RequestIDConfig configures RequestID.
type RequestIDConfig struct {
	Header string
}

// RequestID attaches a request identifier to the context and response. A
// valid incoming identifier is preserved so upstream proxies can correlate
// logs; otherwise a random identifier is generated.
func RequestID() http.Middleware { return RequestIDWith(RequestIDConfig{}) }

// RequestIDWith returns RequestID with custom configuration.
func RequestIDWith(config RequestIDConfig) http.Middleware {
	header := strings.TrimSpace(config.Header)
	if !validHeaderName(header) {
		header = DefaultRequestIDHeader
	}
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil {
				return http.Internal("middleware: request context is missing")
			}
			id := strings.TrimSpace(c.Request.Header.Get(header))
			if !validRequestID(id) {
				generated, err := newRequestID()
				if err != nil {
					return http.Internal("middleware: request id generation failed").With(err)
				}
				id = generated
			}
			c.Set(requestIDKey, id)
			c.Writer.Header().Set(header, id)
			return next(c)
		}
	}
}

// RequestIDFrom returns the request identifier attached by RequestID.
func RequestIDFrom(c *http.Context) string {
	if c == nil {
		return ""
	}
	id, _ := c.Get(requestIDKey).(string)
	return id
}

const requestIDBatch = 256

type requestIDBuffer struct {
	data []byte
	pos  int
}

var requestIDPool = sync.Pool{
	New: func() any {
		size := requestIDBytes * requestIDBatch
		// pos == size forces the first caller to fill the buffer.
		return &requestIDBuffer{data: make([]byte, size), pos: size}
	},
}

func newRequestID() (string, error) {
	buffer := requestIDPool.Get().(*requestIDBuffer)
	if buffer.pos+requestIDBytes > len(buffer.data) {
		if _, err := rand.Read(buffer.data); err != nil {
			requestIDPool.Put(buffer)
			return "", err
		}
		buffer.pos = 0
	}
	raw := buffer.data[buffer.pos : buffer.pos+requestIDBytes]
	buffer.pos += requestIDBytes
	id := base64.RawURLEncoding.EncodeToString(raw)
	requestIDPool.Put(buffer)
	return id, nil
}

func validRequestID(id string) bool {
	if len(id) < minRequestIDLength || len(id) > maxRequestIDLength {
		return false
	}
	for i := 0; i < len(id); i++ {
		switch {
		case id[i] >= 'a' && id[i] <= 'z':
		case id[i] >= 'A' && id[i] <= 'Z':
		case id[i] >= '0' && id[i] <= '9':
		case id[i] == '-', id[i] == '_', id[i] == '.', id[i] == ':':
		default:
			return false
		}
	}
	return true
}

func validHeaderName(name string) bool {
	if name == "" {
		return false
	}
	for i := 0; i < len(name); i++ {
		char := name[i]
		switch {
		case char >= 'a' && char <= 'z':
		case char >= 'A' && char <= 'Z':
		case char >= '0' && char <= '9':
		case char == '-':
		default:
			return false
		}
	}
	return true
}
