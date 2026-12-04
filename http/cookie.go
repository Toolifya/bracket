package http

import (
	stdhttp "net/http"
	"time"
)

// Cookie is an alias for net/http.Cookie so handlers can build cookies without
// a second import.
type Cookie = stdhttp.Cookie

// Cookie returns the named request cookie.
func (c *Context) Cookie(name string) (*stdhttp.Cookie, error) {
	if c == nil {
		return nil, ErrNilContext
	}
	if c.Request == nil {
		return nil, ErrNilRequest
	}
	return c.Request.Cookie(name)
}

// SetCookie adds a Set-Cookie header. Nil cookies are ignored.
func (c *Context) SetCookie(cookie *stdhttp.Cookie) {
	if c == nil || c.Writer == nil || cookie == nil {
		return
	}
	stdhttp.SetCookie(c.Writer, cookie)
}

// DeleteCookie expires name at path "/". Call it before writing the response
// body.
func (c *Context) DeleteCookie(name string) {
	if c == nil || c.Writer == nil || name == "" {
		return
	}
	stdhttp.SetCookie(c.Writer, &stdhttp.Cookie{
		Name:    name,
		Value:   "",
		Path:    "/",
		MaxAge:  -1,
		Expires: time.Unix(1, 0),
	})
}
