package http

import stdhttp "net/http"

// FromStd adapts a standard library handler to a Bracket handler.
func FromStd(h stdhttp.Handler) HandlerFunc {
	return func(c *Context) error {
		h.ServeHTTP(c.Writer, c.Request)
		return nil
	}
}
