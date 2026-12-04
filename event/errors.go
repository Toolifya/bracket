package event

import (
	"errors"
	"fmt"
)

var (
	// ErrNilDispatcher is returned by a nil Dispatcher.
	ErrNilDispatcher = errors.New("event: nil dispatcher")
	// ErrNilContext is returned when a nil context is passed.
	ErrNilContext = errors.New("event: nil context")
	// ErrEmptyName is returned for an empty event name.
	ErrEmptyName = errors.New("event: event name is empty")
	// ErrInvalidName is returned for an unsafe event name.
	ErrInvalidName = errors.New("event: invalid event name")
	// ErrNilHandler is returned when a nil listener is registered.
	ErrNilHandler = errors.New("event: nil listener")
	// ErrNilEvent is matched by NilEventError.
	ErrNilEvent = errors.New("event: nil event payload")
	// ErrUnknownEvent is matched by UnknownEventError.
	ErrUnknownEvent = errors.New("event: unknown event")
	// ErrTypeMismatch is matched by TypeMismatchError.
	ErrTypeMismatch = errors.New("event: listener type mismatch")
)

// NilEventError reports a nil payload passed to a typed dispatcher.
type NilEventError struct {
	Event string
}

func (e *NilEventError) Error() string {
	return fmt.Sprintf("event: %q payload is nil", e.Event)
}

// Is makes errors.Is(err, ErrNilEvent) work.
func (e *NilEventError) Is(target error) bool {
	return target == ErrNilEvent
}

// UnknownEventError reports a dispatch for an event that was never declared.
type UnknownEventError struct {
	Event string
}

func (e *UnknownEventError) Error() string {
	return fmt.Sprintf("event: unknown event %q", e.Event)
}

// Is makes errors.Is(err, ErrUnknownEvent) work.
func (e *UnknownEventError) Is(target error) bool {
	return target == ErrUnknownEvent
}

// TypeMismatchError reports a typed listener receiving another payload type.
type TypeMismatchError struct {
	Value any
	Want  string
}

func (e *TypeMismatchError) Error() string {
	return fmt.Sprintf("event: listener got %T, want %s", e.Value, e.Want)
}

// Is makes errors.Is(err, ErrTypeMismatch) work.
func (e *TypeMismatchError) Is(target error) bool {
	return target == ErrTypeMismatch
}

// ListenerError identifies the listener that failed for an event.
type ListenerError struct {
	Event string
	Index int
	Err   error
}

func (e *ListenerError) Error() string {
	return fmt.Sprintf("event: %q listener %d: %v", e.Event, e.Index, e.Err)
}

// Unwrap exposes the listener's original error.
func (e *ListenerError) Unwrap() error {
	return e.Err
}

// PanicError reports a listener that panicked.
type PanicError struct {
	Event string
	Index int
	Value any
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("event: %q listener %d panicked: %v", e.Event, e.Index, e.Value)
}
