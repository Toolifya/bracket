package http

import "errors"

// ErrorHandler converts an error into a response.
type ErrorHandler func(*Context, error)

// DefaultErrorHandler writes a JSON error body:
//
//	{"error":{"status":404,"message":"not found"}}
//
// Structured validation errors also include a fields object.
func DefaultErrorHandler(c *Context, err error) {
	e := AsError(err)
	if e == nil {
		e = Internal("")
	}
	body := map[string]any{
		"status":  e.Status,
		"message": e.Message,
	}
	var validation ValidationError
	if errors.As(err, &validation) {
		body["fields"] = validation.Violations()
	}
	_ = c.JSON(e.Status, map[string]any{"error": body})
}
