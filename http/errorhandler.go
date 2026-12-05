package http

import (
	"errors"
	stdhttp "net/http"
)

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
	message := e.Message
	if e.Status >= stdhttp.StatusInternalServerError {
		// The kernel already logs the detailed error; never send a custom 5xx
		// message to the client.
		message = stdhttp.StatusText(e.Status)
		if message == "" {
			message = stdhttp.StatusText(stdhttp.StatusInternalServerError)
		}
	}
	body := map[string]any{
		"status":  e.Status,
		"message": message,
	}
	var validation ValidationError
	if errors.As(err, &validation) {
		body["fields"] = validation.Violations()
	}
	_ = c.JSON(e.Status, map[string]any{"error": body})
}
