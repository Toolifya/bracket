package http

import stdhttp "net/http"

// Context carries per-request state through handlers and middleware.
type Context struct {
	Request *stdhttp.Request
	Writer  *ResponseWriter

	// writer is the storage for Writer. Keeping it in the same allocation
	// avoids a second allocation for every request.
	writer ResponseWriter

	route      *Route
	values     []string
	locals     map[string]any
	finalizers []func() error
}

// NewContext creates a request context around a standard response writer.
func NewContext(w stdhttp.ResponseWriter, r *stdhttp.Request) *Context {
	ctx := &Context{Request: r}
	ctx.writer = ResponseWriter{ResponseWriter: w}
	ctx.Writer = &ctx.writer
	return ctx
}

// OnFinish registers fn to run after the response is complete, including after
// panic recovery and error handling. Finalizers run in reverse registration
// order and their errors are logged by the kernel.
func (c *Context) OnFinish(fn func() error) {
	if c == nil || fn == nil {
		return
	}
	c.finalizers = append(c.finalizers, fn)
}

// Param returns the value captured by a named route parameter.
func (c *Context) Param(name string) string {
	if c.route == nil {
		return ""
	}
	for i, key := range c.route.Params {
		if key == name && i < len(c.values) {
			return c.values[i]
		}
	}
	return ""
}

// Route returns the matched route, or nil when no route matched.
func (c *Context) Route() *Route {
	if c == nil {
		return nil
	}
	return c.route
}

// Set stores a value for later middleware or the handler.
func (c *Context) Set(key string, value any) {
	if c.locals == nil {
		c.locals = make(map[string]any)
	}
	c.locals[key] = value
}

// Get returns a value stored with Set.
func (c *Context) Get(key string) any {
	return c.locals[key]
}
