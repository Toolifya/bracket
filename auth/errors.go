package auth

import "github.com/Toolifya/bracket/http"

// ErrUnauthenticated is a 401 HTTP error that policies can return when no
// authenticated user is present.
var ErrUnauthenticated error = http.Unauthorized("authentication required")

// ErrForbidden is a 403 HTTP error that policies can return when the user is
// authenticated but lacks the required role or claim.
var ErrForbidden error = http.Forbidden("forbidden")

// Unauthenticated creates a 401 error with message.
func Unauthenticated(message string) *http.Error {
	return http.Unauthorized(message)
}

// Forbidden creates a 403 error with message.
func Forbidden(message string) *http.Error {
	return http.Forbidden(message)
}
