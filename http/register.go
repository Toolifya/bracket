package http

// Get registers a GET route.
func (r *Router) Get(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return r.Handle(MethodGet, pattern, handler, middleware...)
}

// Post registers a POST route.
func (r *Router) Post(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return r.Handle(MethodPost, pattern, handler, middleware...)
}

// Put registers a PUT route.
func (r *Router) Put(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return r.Handle(MethodPut, pattern, handler, middleware...)
}

// Patch registers a PATCH route.
func (r *Router) Patch(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return r.Handle(MethodPatch, pattern, handler, middleware...)
}

// Delete registers a DELETE route.
func (r *Router) Delete(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return r.Handle(MethodDelete, pattern, handler, middleware...)
}

// Head registers a HEAD route.
func (r *Router) Head(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return r.Handle(MethodHead, pattern, handler, middleware...)
}

// Options registers an OPTIONS route.
func (r *Router) Options(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return r.Handle(MethodOptions, pattern, handler, middleware...)
}
