// Package validation defines the runtime types used by generated Validate
// methods. Rules are evaluated in generated code; this package only collects
// field errors and provides a few string helpers.
package validation

import (
	"errors"
	"strings"
)

// FieldError describes one failed field.
type FieldError struct {
	Field   string
	Message string
}

// Errors is the ordered list of failures produced by a generated Validate
// method. The zero value is ready to use.
type Errors []FieldError

// Add appends a failure for field.
func (e *Errors) Add(field, message string) {
	*e = append(*e, FieldError{Field: field, Message: message})
}

// Empty reports whether there are no failures.
func (e Errors) Empty() bool {
	return len(e) == 0
}

// Error implements error.
func (e Errors) Error() string {
	if len(e) == 0 {
		return ""
	}
	parts := make([]string, 0, len(e))
	for _, item := range e {
		parts = append(parts, item.Field+": "+item.Message)
	}
	return strings.Join(parts, "; ")
}

// Violations returns field -> message. Repeated fields are joined so the
// default HTTP error body stays easy to consume.
func (e Errors) Violations() map[string]string {
	if len(e) == 0 {
		return nil
	}
	violations := make(map[string]string, len(e))
	for _, item := range e {
		if previous, exists := violations[item.Field]; exists {
			violations[item.Field] = previous + "; " + item.Message
			continue
		}
		violations[item.Field] = item.Message
	}
	return violations
}

// Collect appends the field errors in err to errs under prefix. When err is a
// validation.Errors value (possibly wrapped) its fields are prefixed, so a
// nested struct reports paths such as "address.city". Any other error is
// recorded once under prefix. Collect is a no-op for a nil err.
func Collect(errs *Errors, prefix string, err error) {
	if errs == nil || err == nil {
		return
	}
	var list Errors
	if errors.As(err, &list) {
		for _, item := range list {
			field := item.Field
			switch {
			case prefix == "":
			case field == "":
				field = prefix
			default:
				field = prefix + "." + field
			}
			*errs = append(*errs, FieldError{Field: field, Message: item.Message})
		}
		return
	}
	*errs = append(*errs, FieldError{Field: prefix, Message: err.Error()})
}
