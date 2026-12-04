package http

// Middleware wraps a handler with additional behaviour.
type Middleware func(HandlerFunc) HandlerFunc

// Chain composes middleware around h. The first middleware is the outermost.
func Chain(h HandlerFunc, middleware ...Middleware) HandlerFunc {
	for i := len(middleware) - 1; i >= 0; i-- {
		if middleware[i] != nil {
			h = middleware[i](h)
		}
	}
	return h
}
