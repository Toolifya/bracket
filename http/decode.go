package http

import (
	"encoding/json"
	"errors"
	"io"
	"sync"
)

var (
	boundedReaderPool = sync.Pool{New: func() any { return &boundedReader{} }}
	jsonTrailing      struct{}
)

// DefaultMaxJSONBodyBytes is the default JSON request body limit (10 MiB).
// Sunucular büyük gövdeyle bellek tüketimini sınırlamak için bu değeri
// DecodeJSONLimit ile istek bazında daraltabilir.
const DefaultMaxJSONBodyBytes int64 = 10 << 20

// DecodeJSON strictly decodes a single JSON value from the request body using
// DefaultMaxJSONBodyBytes.
func (c *Context) DecodeJSON(v any) error {
	return c.DecodeJSONLimit(v, DefaultMaxJSONBodyBytes)
}

// DecodeJSONLimit is DecodeJSON with an explicit body limit. Non-positive
// limits fall back to DefaultMaxJSONBodyBytes; sınırsız gövde kabul edilmez.
// Aşım ErrBodyTooLarge döndürür ve AsError bunu 413'e çevirir.
func (c *Context) DecodeJSONLimit(v any, limit int64) error {
	if c == nil {
		return ErrNilContext
	}
	if c.Request == nil {
		return ErrNilRequest
	}
	if c.Request.Body == nil {
		return ErrNilBody
	}
	if limit <= 0 {
		limit = DefaultMaxJSONBodyBytes
	}
	if c.Request.ContentLength > limit {
		return ErrBodyTooLarge
	}

	reader := boundedReaderPool.Get().(*boundedReader)
	reader.reader = c.Request.Body
	reader.remaining = limit
	defer func() {
		// Drop the request body reference before returning the reader.
		reader.reader = nil
		boundedReaderPool.Put(reader)
	}()
	decoder := json.NewDecoder(reader)

	if err := decoder.Decode(v); err != nil {
		if errors.Is(err, ErrBodyTooLarge) {
			return ErrBodyTooLarge
		}
		return err
	}
	if err := decoder.Decode(&jsonTrailing); err != io.EOF {
		if errors.Is(err, ErrBodyTooLarge) {
			return ErrBodyTooLarge
		}
		if err == nil {
			return errors.New("request body must contain a single JSON value")
		}
		return err
	}
	return nil
}

// boundedReader allows one probe byte beyond the limit so a body of exactly
// limit bytes still reaches EOF cleanly, while any extra byte reports
// ErrBodyTooLarge instead of a generic truncated JSON error.
type boundedReader struct {
	reader    io.Reader
	remaining int64
}

func (r *boundedReader) Read(p []byte) (int, error) {
	if int64(len(p)) > r.remaining+1 {
		p = p[:r.remaining+1]
	}
	n, err := r.reader.Read(p)
	if int64(n) > r.remaining {
		return 0, ErrBodyTooLarge
	}
	r.remaining -= int64(n)
	return n, err
}
