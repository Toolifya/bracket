package http

import "runtime/debug"

func (k *Kernel) recoverPanic(c *Context) {
	recovered := recover()
	if recovered == nil {
		return
	}

	k.logger.Error("http: panic recovered",
		"method", c.Request.Method,
		"path", c.Request.URL.Path,
		"panic", recovered,
		"stack", string(debug.Stack()),
	)
	if c.Writer.Wrote() {
		return
	}

	handler := k.errorHandler
	if handler == nil {
		handler = DefaultErrorHandler
	}
	handler(c, Internal(""))
}
