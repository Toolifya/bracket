package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	stdhttp "net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var jsonBufferPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

const maxPooledJSONBuffer = 64 << 10

// JSON marshals v and writes it with the given status code.
func (c *Context) JSON(status int, v any) error {
	buffer := jsonBufferPool.Get().(*bytes.Buffer)
	buffer.Reset()
	if err := json.NewEncoder(buffer).Encode(v); err != nil {
		putJSONBuffer(buffer)
		return err
	}
	body := buffer.Bytes()
	if len(body) > 0 && body[len(body)-1] == '\n' {
		body = body[:len(body)-1]
	}
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, err := c.Writer.Write(body)
	putJSONBuffer(buffer)
	return err
}

// putJSONBuffer returns ordinary responses to the pool but lets a single large
// response be collected instead of pinning its backing array for the process.
func putJSONBuffer(buffer *bytes.Buffer) {
	if buffer.Cap() <= maxPooledJSONBuffer {
		jsonBufferPool.Put(buffer)
	}
}

// String writes a plain-text response.
func (c *Context) String(status int, format string, args ...any) error {
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, err := fmt.Fprintf(c.Writer, format, args...)
	return err
}

// HTML writes a raw HTML response.
func (c *Context) HTML(status int, body string) error {
	c.Writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, err := c.Writer.Write([]byte(body))
	return err
}

// NoContent writes a response without a body.
func (c *Context) NoContent(status int) error {
	if c == nil || c.Writer == nil {
		return ErrNilContext
	}
	c.Writer.WriteHeader(status)
	return nil
}

// Bytes writes raw bytes with the given content type. An empty content type
// uses application/octet-stream.
func (c *Context) Bytes(status int, contentType string, data []byte) error {
	if c == nil || c.Writer == nil {
		return ErrNilContext
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	c.Writer.Header().Set("Content-Type", contentType)
	c.Writer.WriteHeader(status)
	_, err := c.Writer.Write(data)
	return err
}

// Stream copies source to the response with the given status and content type.
// The caller owns source and must close it when needed.
func (c *Context) Stream(status int, contentType string, source io.Reader) error {
	if c == nil || c.Writer == nil {
		return ErrNilContext
	}
	if source == nil {
		return ErrNilBody
	}
	if contentType != "" {
		c.Writer.Header().Set("Content-Type", contentType)
	}
	c.Writer.WriteHeader(status)
	_, err := io.Copy(c.Writer, source)
	return err
}

// Download writes data as a browser attachment. The file name is sanitized so
// it cannot inject response headers or path separators.
func (c *Context) Download(filename string, data []byte) error {
	if c == nil || c.Writer == nil {
		return ErrNilContext
	}
	c.Writer.Header().Set("Content-Disposition", attachmentHeader(filename))
	return c.Bytes(StatusOK, "application/octet-stream", data)
}

// SendContent serves content with Range, HEAD and conditional request support.
// name is used for content type detection and modTime for Last-Modified. The
// caller owns content and should close it when it also implements io.Closer.
func (c *Context) SendContent(name string, modTime time.Time, content io.ReadSeeker) error {
	if c == nil || c.Writer == nil {
		return ErrNilContext
	}
	if c.Request == nil {
		return ErrNilRequest
	}
	if content == nil {
		return ErrNilBody
	}
	stdhttp.ServeContent(c.Writer, c.Request, name, modTime, content)
	return nil
}

func attachmentHeader(filename string) string {
	safe := sanitizeDownloadName(filename)
	return `attachment; filename="` + safe + `"; filename*=UTF-8''` + url.PathEscape(safe)
}

func sanitizeDownloadName(name string) string {
	name = strings.ReplaceAll(name, "\\", "_")
	name = strings.Map(func(r rune) rune {
		switch {
		case r == '/':
			return '_'
		case r == '"' || r == '\r' || r == '\n' || r == 0 || r < 0x20 || r == 0x7f:
			return -1
		default:
			return r
		}
	}, name)
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." {
		return "download"
	}
	return name
}

// Redirect sends a redirect to url.
func (c *Context) Redirect(status int, url string) error {
	stdhttp.Redirect(c.Writer, c.Request, url, status)
	return nil
}
