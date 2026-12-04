package main

import (
	"strings"

	"github.com/Toolifya/bracket/http"
	"github.com/Toolifya/bracket/middleware"
)

// requireJSON is a hand-written middleware referenced directly from a route
// annotation, showing that generated code and user code share one type system.
func requireJSON(next http.HandlerFunc) http.HandlerFunc {
	return func(c *http.Context) error {
		contentType := c.Request.Header.Get("Content-Type")
		if !strings.HasPrefix(contentType, "application/json") {
			return http.NewError(http.StatusUnsupportedMediaType, "Content-Type must be application/json")
		}
		return next(c)
	}
}

// requireSignedURL protects the demo media route with middleware.SignedURL.
func requireSignedURL(next http.HandlerFunc) http.HandlerFunc {
	return middleware.SignedURL(demoSignedURLSecret)(next)
}
