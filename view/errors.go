package view

import (
	"errors"
	"fmt"
	"strings"
)

// Errors reported by the view layer.
var (
	ErrNilFS       = errors.New("view: nil filesystem")
	ErrNilEngine   = errors.New("view: nil engine")
	ErrNilContext  = errors.New("view: nil context")
	ErrNilWriter   = errors.New("view: nil writer")
	ErrInvalidSpec = errors.New("view: invalid spec")
)

// UnknownViewError reports a page name that was not declared in Spec.Pages.
type UnknownViewError struct {
	Name      string
	Available []string
}

// Error implements error.
func (e *UnknownViewError) Error() string {
	if len(e.Available) == 0 {
		return fmt.Sprintf("view: unknown view %q", e.Name)
	}
	return fmt.Sprintf("view: unknown view %q (available: %s)", e.Name, strings.Join(e.Available, ", "))
}

// TemplateError reports a template file that could not be read or parsed.
type TemplateError struct {
	Path string
	Err  error
}

// Error implements error.
func (e *TemplateError) Error() string {
	return fmt.Sprintf("view: template %s: %v", e.Path, e.Err)
}

// Unwrap exposes the underlying error.
func (e *TemplateError) Unwrap() error { return e.Err }

// RenderError reports a failure while executing a compiled page.
type RenderError struct {
	Name string
	Err  error
}

// Error implements error.
func (e *RenderError) Error() string {
	return fmt.Sprintf("view: render %s: %v", e.Name, e.Err)
}

// Unwrap exposes the underlying error.
func (e *RenderError) Unwrap() error { return e.Err }
