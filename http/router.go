package http

import (
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/Toolifya/bracket/internal/routepattern"
)

// Router holds a static route tree. Registration happens at start-up from
// generated code; matching never uses reflection.
type Router struct {
	root *node
}

// NewRouter creates an empty router.
func NewRouter() *Router {
	return &Router{root: &node{}}
}

// Handle registers a route. Invalid patterns, nil handlers and duplicate
// method+path pairs panic: they are programming errors that generated code
// should catch before deployment.
func (r *Router) Handle(method, rawPattern string, handler HandlerFunc, middleware ...Middleware) *Route {
	method = strings.ToUpper(strings.TrimSpace(method))
	if method == "" || !validMethod(method) {
		panic(fmt.Sprintf("http: invalid method %q", method))
	}
	if handler == nil {
		panic(fmt.Sprintf("http: nil handler for %s %s", method, rawPattern))
	}

	pattern, err := routepattern.Parse(rawPattern)
	if err != nil {
		panic("http: " + err.Error())
	}

	route := &Route{
		Method:  method,
		Pattern: pattern.Path,
		Handler: Chain(handler, middleware...),
	}
	for _, segment := range pattern.Segments {
		if segment.Kind != routepattern.Static {
			route.Params = append(route.Params, segment.Value)
		}
	}

	r.root.insert(pattern.Segments, route)
	return route
}

func (r *Router) match(method, requestPath string) (*Route, []string, []string) {
	method = strings.ToUpper(strings.TrimSpace(method))

	// Most request paths have only a few segments. Split into a stack buffer so
	// the common case does not allocate a slice per request; longer paths fall
	// back to the heap through append growth.
	var buffer [16]string
	segments := buffer[:0]
	if path := cleanRequestPath(requestPath); path != "/" {
		rest := strings.TrimPrefix(path, "/")
		for {
			index := strings.IndexByte(rest, '/')
			if index < 0 {
				segments = append(segments, rest)
				break
			}
			segments = append(segments, rest[:index])
			rest = rest[index+1:]
		}
	}

	endpoint, values, ok := r.root.find(segments, nil)
	if !ok {
		return nil, nil, nil
	}
	if route, exists := endpoint.routes[method]; exists {
		return route, values, nil
	}
	if method == MethodHead {
		if route, exists := endpoint.routes[MethodGet]; exists {
			return route, values, nil
		}
	}
	return nil, nil, endpoint.allowed()
}

func validMethod(method string) bool {
	for i := 0; i < len(method); i++ {
		c := method[i]
		switch {
		case c >= 'A' && c <= 'Z':
		case c >= '0' && c <= '9':
		case c == '-', c == '_':
		default:
			return false
		}
	}
	return true
}

func cleanRequestPath(p string) string {
	if p == "" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return path.Clean(p)
}

type node struct {
	static   map[string]*node
	param    *node
	catchAll *node
	routes   map[string]*Route
}

func (n *node) insert(segments []routepattern.Segment, route *Route) {
	if len(segments) == 0 {
		if n.routes == nil {
			n.routes = make(map[string]*Route)
		}
		if existing := n.routes[route.Method]; existing != nil {
			panic(fmt.Sprintf("http: duplicate route %s %s (already registered as %s)",
				route.Method, route.Pattern, existing.Pattern))
		}
		n.routes[route.Method] = route
		return
	}

	segment := segments[0]
	switch segment.Kind {
	case routepattern.Static:
		if n.static == nil {
			n.static = make(map[string]*node)
		}
		child := n.static[segment.Value]
		if child == nil {
			child = &node{}
			n.static[segment.Value] = child
		}
		child.insert(segments[1:], route)
	case routepattern.Param:
		if n.param == nil {
			n.param = &node{}
		}
		n.param.insert(segments[1:], route)
	case routepattern.CatchAll:
		if n.catchAll == nil {
			n.catchAll = &node{}
		}
		n.catchAll.insert(segments[1:], route)
	}
}

func (n *node) find(segments []string, values []string) (*node, []string, bool) {
	if len(segments) == 0 && len(n.routes) > 0 {
		return n, values, true
	}

	if len(segments) > 0 {
		if child := n.static[segments[0]]; child != nil {
			if endpoint, matched, ok := child.find(segments[1:], values); ok {
				return endpoint, matched, true
			}
		}
		if n.param != nil {
			if endpoint, matched, ok := n.param.find(segments[1:], append(values, segments[0])); ok {
				return endpoint, matched, true
			}
		}
	}

	if n.catchAll != nil {
		rest := strings.Join(segments, "/")
		if endpoint, matched, ok := n.catchAll.find(nil, append(values, rest)); ok {
			return endpoint, matched, true
		}
	}

	return nil, nil, false
}

func (n *node) allowed() []string {
	if len(n.routes) == 0 {
		return nil
	}
	methods := make([]string, 0, len(n.routes)+1)
	for method := range n.routes {
		methods = append(methods, method)
	}
	hasGet, hasHead := false, false
	for _, method := range methods {
		hasGet = hasGet || method == MethodGet
		hasHead = hasHead || method == MethodHead
	}
	if hasGet && !hasHead {
		methods = append(methods, MethodHead)
	}
	sort.Strings(methods)
	return methods
}
