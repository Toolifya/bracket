package http

import "strings"

// Group registers routes under a shared prefix and middleware stack.
type Group struct {
	router     *Router
	prefix     string
	middleware []Middleware
}

// Group creates a sibling group.
func (r *Router) Group(prefix string, middleware ...Middleware) *Group {
	return &Group{
		router:     r,
		prefix:     normalizePrefix(prefix),
		middleware: copyMiddleware(middleware),
	}
}

// Group creates a nested group inheriting the parent's prefix and middleware.
func (g *Group) Group(prefix string, middleware ...Middleware) *Group {
	return &Group{
		router:     g.router,
		prefix:     g.prefix + normalizePrefix(prefix),
		middleware: joinMiddleware(g.middleware, middleware),
	}
}

// Use appends middleware to routes registered on this group afterwards.
func (g *Group) Use(middleware ...Middleware) *Group {
	g.middleware = append(g.middleware, middleware...)
	return g
}

// Handle registers a route inside the group.
func (g *Group) Handle(method, pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	all := joinMiddleware(g.middleware, middleware)
	return g.router.Handle(method, g.prefix+pattern, handler, all...)
}

// Get registers a GET route inside the group.
func (g *Group) Get(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return g.Handle(MethodGet, pattern, handler, middleware...)
}

// Post registers a POST route inside the group.
func (g *Group) Post(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return g.Handle(MethodPost, pattern, handler, middleware...)
}

// Put registers a PUT route inside the group.
func (g *Group) Put(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return g.Handle(MethodPut, pattern, handler, middleware...)
}

// Patch registers a PATCH route inside the group.
func (g *Group) Patch(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return g.Handle(MethodPatch, pattern, handler, middleware...)
}

// Delete registers a DELETE route inside the group.
func (g *Group) Delete(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return g.Handle(MethodDelete, pattern, handler, middleware...)
}

// Head registers a HEAD route inside the group.
func (g *Group) Head(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return g.Handle(MethodHead, pattern, handler, middleware...)
}

// Options registers an OPTIONS route inside the group.
func (g *Group) Options(pattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	return g.Handle(MethodOptions, pattern, handler, middleware...)
}

func normalizePrefix(prefix string) string {
	prefix = strings.TrimSpace(prefix)
	if prefix == "" || prefix == "/" {
		return ""
	}
	if !strings.HasPrefix(prefix, "/") {
		prefix = "/" + prefix
	}
	prefix = strings.TrimRight(prefix, "/")
	if prefix == "/" {
		return ""
	}
	return prefix
}

func copyMiddleware(middleware []Middleware) []Middleware {
	if len(middleware) == 0 {
		return nil
	}
	clone := make([]Middleware, len(middleware))
	copy(clone, middleware)
	return clone
}

func joinMiddleware(base, extra []Middleware) []Middleware {
	if len(extra) == 0 {
		return copyMiddleware(base)
	}
	joined := make([]Middleware, 0, len(base)+len(extra))
	joined = append(joined, base...)
	joined = append(joined, extra...)
	return joined
}
