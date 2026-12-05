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

// String writes a formatted plain-text response. format is a fmt format
// string; pass user input as an argument (c.String(200, "%s", input)) or use
// Text.
func (c *Context) String(status int, format string, args ...any) error {
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, err := fmt.Fprintf(c.Writer, format, args...)
	return err
}

// Text writes body as plain text without interpreting format verbs. Prefer it
// when body comes from user input.
func (c *Context) Text(status int, body string) error {
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(status)
	_, err := c.Writer.Write([]byte(body))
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

// NotModified sets ETag and returns true when the request's If-None-Match
// matches it, after writing a 304 response. Handlers should return early when
// it returns true.
func (c *Context) NotModified(etag string) bool {
	if c == nil || c.Writer == nil || c.Request == nil || etag == "" {
		return false
	}
	c.Writer.Header().Set("ETag", etag)
	if !etagMatches(c.Request.Header.Get("If-None-Match"), etag) {
		return false
	}
	c.Writer.WriteHeader(StatusNotModified)
	return true
}

func etagMatches(header, etag string) bool {
	if header == "" {
		return false
	}
	target := strings.TrimPrefix(strings.TrimSpace(etag), "W/")
	for _, candidate := range strings.Split(header, ",") {
		candidate = strings.TrimSpace(candidate)
		if candidate == "*" {
			return true
		}
		if strings.TrimPrefix(candidate, "W/") == target {
			return true
		}
	}
	return false
}

// Redirect sends a redirect to target. It rejects control characters and
// javascript:, data: and vbscript: schemes, but it still accepts absolute and
// protocol-relative URLs. Use RedirectLocal when target comes from user input.
func (c *Context) Redirect(status int, target string) error {
	if unsafeRedirectTarget(target) {
		return BadRequest("redirect target is not allowed")
	}
	stdhttp.Redirect(c.Writer, c.Request, target, status)
	return nil
}

// RedirectLocal sends a redirect only when target is a local path such as
// "/login". It rejects absolute URLs, protocol-relative targets ("//host"),
// backslash tricks and control characters. Use it for user-supplied targets.
func (c *Context) RedirectLocal(status int, target string) error {
	if !localRedirectTarget(target) {
		return BadRequest("redirect target must be a local path")
	}
	stdhttp.Redirect(c.Writer, c.Request, target, status)
	return nil
}

func localRedirectTarget(target string) bool {
	if target == "" || !strings.HasPrefix(target, "/") {
		return false
	}
	if strings.HasPrefix(target, "//") || strings.HasPrefix(target, "/\\") {
		return false
	}
	for index := 0; index < len(target); index++ {
		char := target[index]
		if char < 0x20 || char == 0x7f || char == '\\' {
			return false
		}
	}
	return true
}

func unsafeRedirectTarget(target string) bool {
	for index := 0; index < len(target); index++ {
		char := target[index]
		if char < 0x20 || char == 0x7f {
			return true
		}
	}
	lower := strings.ToLower(strings.TrimSpace(target))
	return strings.HasPrefix(lower, "javascript:") ||
		strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "vbscript:")
}
