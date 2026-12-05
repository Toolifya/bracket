package http

import (
	"strings"
	"testing"
)

func testRoute(t *testing.T, router *Router, method, pattern string) *Route {
	t.Helper()
	return router.Handle(method, pattern, func(*Context) error { return nil })
}

func paramValue(route *Route, values []string, name string) string {
	for i, key := range route.Params {
		if key == name && i < len(values) {
			return values[i]
		}
	}
	return ""
}

func TestRouterMatch(t *testing.T) {
	router := NewRouter()
	testRoute(t, router, MethodGet, "/")
	testRoute(t, router, MethodGet, "/health")
	testRoute(t, router, MethodPost, "/users")
	testRoute(t, router, MethodGet, "/users/{id}")
	testRoute(t, router, MethodGet, "/files/{path...}")
	testRoute(t, router, MethodGet, "/users/me")
	testRoute(t, router, MethodGet, "/a/b/d")
	testRoute(t, router, MethodGet, "/a/{x}/c")

	tests := []struct {
		method     string
		path       string
		wantRoute  string
		wantParam  string
		wantValue  string
		wantStatus int
	}{
		{MethodGet, "/", "/", "", "", 0},
		{MethodGet, "/health/", "/health", "", "", 0},
		{MethodGet, "/users/42", "/users/{id}", "id", "42", 0},
		{MethodGet, "/users/42/", "/users/{id}", "id", "42", 0},
		{MethodGet, "/users/me", "/users/me", "", "", 0},
		{MethodGet, "/files/a/b.txt", "/files/{path...}", "path", "a/b.txt", 0},
		{MethodGet, "/files", "/files/{path...}", "path", "", 0},
		{MethodGet, "/a/b/d", "/a/b/d", "", "", 0},
		{MethodGet, "/a/b/c", "/a/{x}/c", "x", "b", 0},
		{MethodHead, "/health", "/health", "", "", 0},
		{MethodGet, "/../health", "/health", "", "", 0},
		{MethodGet, "/missing", "", "", "", 404},
		{MethodGet, "/users/42/extra", "", "", "", 404},
		{MethodGet, "/users", "", "", "", 405},
		{MethodPost, "/health", "", "", "", 405},
	}

	for _, test := range tests {
		route, values, allowed := router.match(test.method, test.path)
		switch test.wantStatus {
		case 404:
			if route != nil || allowed != nil {
				t.Errorf("%s %s = route %v, allowed %v; want 404", test.method, test.path, route, allowed)
			}
		case 405:
			if route != nil || len(allowed) == 0 {
				t.Errorf("%s %s = route %v, allowed %v; want 405", test.method, test.path, route, allowed)
			}
		default:
			if route == nil {
				t.Errorf("%s %s did not match, allowed %v", test.method, test.path, allowed)
				continue
			}
			if route.Pattern != test.wantRoute {
				t.Errorf("%s %s matched %q, want %q", test.method, test.path, route.Pattern, test.wantRoute)
			}
			if test.wantParam != "" {
				if got := paramValue(route, values, test.wantParam); got != test.wantValue {
					t.Errorf("%s %s param %q = %q, want %q", test.method, test.path, test.wantParam, got, test.wantValue)
				}
			}
		}
	}
}

func TestRouterMethodNotAllowed(t *testing.T) {
	router := NewRouter()
	testRoute(t, router, MethodGet, "/health")

	route, _, allowed := router.match(MethodPost, "/health")
	if route != nil {
		t.Fatal("unexpected route match")
	}
	want := []string{MethodGet, MethodHead}
	if len(allowed) != len(want) || allowed[0] != want[0] || allowed[1] != want[1] {
		t.Fatalf("allowed = %v, want %v", allowed, want)
	}
}

func TestRouterRegistrationPanics(t *testing.T) {
	handler := func(*Context) error { return nil }
	tests := []struct {
		name    string
		prepare func(*Router)
	}{
		{"missing slash", func(r *Router) { r.Get("health", handler) }},
		{"nil handler", func(r *Router) { r.Get("/health", nil) }},
		{"invalid method", func(r *Router) { r.Handle("GE T", "/health", handler) }},
		{"bad pattern", func(r *Router) { r.Get("/files/{path...}/x", handler) }},
		{"duplicate", func(r *Router) {
			r.Get("/health", handler)
			r.Get("/health/", handler)
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			test.prepare(NewRouter())
		})
	}
}

// TestRouterMatchesPathWithManySegments exercises paths longer than the router's
// stack buffer so the heap-growth path stays correct.
func TestRouterMatchesPathWithManySegments(t *testing.T) {
	router := NewRouter()
	router.Handle(MethodGet, "/files/{path...}", func(*Context) error { return nil })

	path := "/files" + strings.Repeat("/seg", 40)
	want := strings.TrimPrefix(strings.Repeat("/seg", 40), "/")

	route, values, allowed := router.match(MethodGet, path)
	if route == nil || len(allowed) != 0 {
		t.Fatalf("deep path did not match: route=%v allowed=%v", route, allowed)
	}
	if len(values) != 1 || values[0] != want {
		t.Fatalf("catch-all values = %#v, want [%q]", values, want)
	}
}
