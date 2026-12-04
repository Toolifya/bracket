package view

import (
	"bytes"
	"io"
	stdhttp "net/http"

	"github.com/Toolifya/bracket/http"
)

const contentType = "text/html; charset=utf-8"

// Render executes name into a buffer and only then writes the response. If the
// template fails, the response status and body are left untouched.
func (e *Engine) Render(c *http.Context, status int, name string, data any) error {
	if c == nil {
		return ErrNilContext
	}
	if c.Writer == nil || c.Writer.ResponseWriter == nil {
		return ErrNilWriter
	}
	body, err := e.render(name, data)
	if err != nil {
		return err
	}
	if status == 0 {
		status = stdhttp.StatusOK
	}
	c.Writer.Header().Set("Content-Type", contentType)
	c.Writer.WriteHeader(status)
	_, err = c.Writer.Write(body)
	return err
}

// RenderWriter executes name and writes the complete result to writer.
func (e *Engine) RenderWriter(writer io.Writer, name string, data any) error {
	if writer == nil {
		return ErrNilWriter
	}
	body, err := e.render(name, data)
	if err != nil {
		return err
	}
	_, err = writer.Write(body)
	return err
}

// Names returns the declared page names in sorted order.
func (e *Engine) Names() []string {
	if e == nil {
		return nil
	}
	return append([]string(nil), e.names...)
}

// Has reports whether name was declared.
func (e *Engine) Has(name string) bool {
	if e == nil {
		return false
	}
	_, ok := e.pages[name]
	return ok
}

func (e *Engine) render(name string, data any) ([]byte, error) {
	if e == nil {
		return nil, ErrNilEngine
	}
	page, ok := e.pages[name]
	if !ok {
		return nil, &UnknownViewError{Name: name, Available: append([]string(nil), e.names...)}
	}
	var body bytes.Buffer
	if err := page.template.ExecuteTemplate(&body, page.target, data); err != nil {
		return nil, &RenderError{Name: name, Err: err}
	}
	return body.Bytes(), nil
}
