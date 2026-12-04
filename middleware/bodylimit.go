package middleware

import (
	"io"
	stdhttp "net/http"

	"github.com/Toolifya/bracket/http"
)

// BodyLimit caps the number of request body bytes a handler may read.
//
// Requests whose Content-Length exceeds maxBytes are rejected with 413 before
// the handler runs. Chunked or otherwise unknown-length bodies are limited
// while reading; reading past the limit returns http.ErrBodyTooLarge, which the
// default error handler maps to 413. A non-positive maxBytes disables the
// limit.
//
// BodyLimit is an outer guard. Binding helpers keep their own defaults, so use
// DecodeJSONLimit or BindFormLimit when a route needs a tighter limit.
func BodyLimit(maxBytes int64) http.Middleware {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(c *http.Context) error {
			if c == nil || c.Request == nil {
				return http.Internal("middleware: request context is missing")
			}
			if maxBytes <= 0 {
				return next(c)
			}
			if c.Request.ContentLength > maxBytes {
				return http.ErrBodyTooLarge
			}
			if c.Request.Body == nil || c.Request.Body == stdhttp.NoBody {
				return next(c)
			}
			c.Request.Body = &limitedBody{reader: c.Request.Body, remaining: maxBytes}
			return next(c)
		}
	}
}

// limitedBody reports ErrBodyTooLarge as soon as the reader produces more than
// the configured number of bytes. It probes one byte after the limit so a body
// of exactly the limit still reaches EOF cleanly.
type limitedBody struct {
	reader    io.ReadCloser
	remaining int64
	exceeded  bool
}

func (b *limitedBody) Read(p []byte) (int, error) {
	if b.exceeded {
		return 0, http.ErrBodyTooLarge
	}
	if len(p) == 0 {
		return 0, nil
	}
	if b.remaining == 0 {
		var probe [1]byte
		n, err := b.reader.Read(probe[:])
		if n > 0 {
			b.exceeded = true
			return 0, http.ErrBodyTooLarge
		}
		return 0, err
	}
	if int64(len(p)) > b.remaining {
		p = p[:b.remaining]
	}
	n, err := b.reader.Read(p)
	b.remaining -= int64(n)
	return n, err
}

func (b *limitedBody) Close() error {
	return b.reader.Close()
}
