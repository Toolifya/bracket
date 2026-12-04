package http

import (
	"testing"
)

func recorderMiddleware(calls *[]string, name string) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			*calls = append(*calls, name)
			return next(c)
		}
	}
}

func TestGroupMiddlewareOrder(t *testing.T) {
	router := NewRouter()
	var calls []string

	api := router.Group("/api", recorderMiddleware(&calls, "api"))
	v1 := api.Group("/v1", recorderMiddleware(&calls, "v1"))
	v1.Get("/items/{id}", func(c *Context) error {
		calls = append(calls, "handler:"+c.Param("id"))
		return nil
	}, recorderMiddleware(&calls, "route"))

	route, values, _ := router.match(MethodGet, "/api/v1/items/7")
	if route == nil {
		t.Fatal("route did not match")
	}
	ctx := &Context{route: route, values: values}
	if err := route.Handler(ctx); err != nil {
		t.Fatalf("handler error: %v", err)
	}

	want := []string{"api", "v1", "route", "handler:7"}
	if len(calls) != len(want) {
		t.Fatalf("calls = %v, want %v", calls, want)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Errorf("calls = %v, want %v", calls, want)
		}
	}
}

func TestGroupUse(t *testing.T) {
	router := NewRouter()
	var calls []string
	group := router.Group("/api")
	group.Get("/first", func(*Context) error {
		calls = append(calls, "first")
		return nil
	})
	group.Use(recorderMiddleware(&calls, "late"))
	group.Get("/second", func(*Context) error {
		calls = append(calls, "second")
		return nil
	})

	first, _, _ := router.match(MethodGet, "/api/first")
	second, _, _ := router.match(MethodGet, "/api/second")
	_ = first.Handler(&Context{})
	_ = second.Handler(&Context{})

	want := []string{"first", "late", "second"}
	for i := range want {
		if calls[i] != want[i] {
			t.Fatalf("calls = %v, want %v", calls, want)
		}
	}
}

func TestNestedGroupPrefix(t *testing.T) {
	router := NewRouter()
	router.Group("api/").Group("/v1/").Get("/ping", func(*Context) error { return nil })

	if route, _, _ := router.match(MethodGet, "/api/v1/ping"); route == nil {
		t.Fatal("nested group prefix did not match")
	}
}
