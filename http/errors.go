package http

import (
	"context"
	"errors"
	"fmt"
	stdhttp "net/http"
)

// ErrNilContext is returned when a context-dependent helper receives nil.
var ErrNilContext = errors.New("http: nil context")

// ErrNilRequest is returned when a request-dependent helper receives nil.
var ErrNilRequest = errors.New("http: nil request")

// ErrNilBody is returned when a request has no readable body.
var ErrNilBody = errors.New("http: nil request body")

// ErrNilWriter is returned when a streaming helper receives a nil destination
// writer.
var ErrNilWriter = errors.New("http: nil writer")

// ErrBodyTooLarge is returned when a request body exceeds the configured
// limit. AsError maps it to 413.
var ErrBodyTooLarge = errors.New("http: request body too large")

// ErrResponseStarted is returned when a helper needs to set response headers
// after the response has already begun.
var ErrResponseStarted = errors.New("http: response already started")

// ErrNilEventStream is returned when an EventStream method is called on a nil
// or uninitialized stream.
var ErrNilEventStream = errors.New("http: nil event stream")

// ErrInvalidEvent is returned when an SSE event name, id or retry value cannot
// be represented in the wire format.
var ErrInvalidEvent = errors.New("http: invalid event stream field")

// ErrUnsupportedFormContentType is returned when a form body is neither
// application/x-www-form-urlencoded nor multipart/form-data. AsError maps it to
// 415.
var ErrUnsupportedFormContentType = errors.New("http: unsupported form content type")

// ErrNoFormBinder is returned when the target type has no generated BindForm
// method. Form binding is opt-in through the form struct tag.
var ErrNoFormBinder = errors.New("http: form binding is not generated for the request type")

// Error is an HTTP-aware error that handlers and middleware can return.
type Error struct {
	Status  int
	Message string
	Err     error
}

// ValidationError is implemented by structured validation failures. The
// default error handler turns them into 422 responses with a fields map.
type ValidationError interface {
	error
	Violations() map[string]string
}

// NewError creates an HTTP error. Empty messages use the standard status text.
func NewError(status int, message string) *Error {
	if status == 0 {
		status = stdhttp.StatusInternalServerError
	}
	if message == "" {
		message = stdhttp.StatusText(status)
	}
	return &Error{Status: status, Message: message}
}

// Error implements error.
func (e *Error) Error() string {
	if e.Err == nil {
		return fmt.Sprintf("%d %s", e.Status, e.Message)
	}
	return fmt.Sprintf("%d %s: %v", e.Status, e.Message, e.Err)
}

// Unwrap exposes the wrapped error.
func (e *Error) Unwrap() error {
	return e.Err
}

// With returns a copy that wraps err for logging without exposing it to clients.
func (e *Error) With(err error) *Error {
	clone := *e
	clone.Err = err
	return &clone
}

// AsError converts any error to an *Error. Unknown errors become 500s and
// structured validation failures become 422s.
func AsError(err error) *Error {
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrBodyTooLarge) {
		return &Error{
			Status:  stdhttp.StatusRequestEntityTooLarge,
			Message: "request body is too large",
			Err:     err,
		}
	}
	if errors.Is(err, ErrUnsupportedFormContentType) {
		return &Error{
			Status:  stdhttp.StatusUnsupportedMediaType,
			Message: "unsupported form content type",
			Err:     err,
		}
	}
	if errors.Is(err, ErrFileNotFound) {
		return &Error{
			Status:  stdhttp.StatusBadRequest,
			Message: "uploaded file is required",
			Err:     err,
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &Error{
			Status:  stdhttp.StatusGatewayTimeout,
			Message: "request timed out",
			Err:     err,
		}
	}
	var problem *Problem
	if errors.As(err, &problem) {
		clone := *problem
		clone.Status = normalizeProblemStatus(clone.Status)
		if clone.Title == "" {
			clone.Title = stdhttp.StatusText(clone.Status)
		}
		return &Error{Status: clone.Status, Message: clone.Title, Err: err}
	}
	var target *Error
	if errors.As(err, &target) {
		clone := *target
		if clone.Status == 0 {
			clone.Status = stdhttp.StatusInternalServerError
		}
		if clone.Message == "" {
			clone.Message = stdhttp.StatusText(clone.Status)
		}
		return &clone
	}
	var validation ValidationError
	if errors.As(err, &validation) {
		return &Error{
			Status:  stdhttp.StatusUnprocessableEntity,
			Message: "validation failed",
			Err:     err,
		}
	}
	return &Error{
		Status:  stdhttp.StatusInternalServerError,
		Message: stdhttp.StatusText(stdhttp.StatusInternalServerError),
		Err:     err,
	}
}

// BadRequest creates a 400 error.
func BadRequest(message string) *Error { return NewError(stdhttp.StatusBadRequest, message) }

// Unauthorized creates a 401 error.
func Unauthorized(message string) *Error { return NewError(stdhttp.StatusUnauthorized, message) }

// Forbidden creates a 403 error.
func Forbidden(message string) *Error { return NewError(stdhttp.StatusForbidden, message) }

// NotFound creates a 404 error.
func NotFound(message string) *Error { return NewError(stdhttp.StatusNotFound, message) }

// MethodNotAllowed creates a 405 error.
func MethodNotAllowed(message string) *Error {
	return NewError(stdhttp.StatusMethodNotAllowed, message)
}

// Conflict creates a 409 error.
func Conflict(message string) *Error { return NewError(stdhttp.StatusConflict, message) }

// Unprocessable creates a 422 error.
func Unprocessable(message string) *Error {
	return NewError(stdhttp.StatusUnprocessableEntity, message)
}

// Internal creates a 500 error.
func Internal(message string) *Error {
	return NewError(stdhttp.StatusInternalServerError, message)
}
