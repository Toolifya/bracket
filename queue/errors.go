package queue

import (
	"errors"
	"fmt"
)

var (
	// ErrNilQueue is returned by a nil Queue.
	ErrNilQueue = errors.New("queue: nil queue")
	// ErrNilContext is returned when a nil context is passed.
	ErrNilContext = errors.New("queue: nil context")
	// ErrEmpty is returned by Reserve when no job is available.
	ErrEmpty = errors.New("queue: queue is empty")
	// ErrNotFound is returned when a job cannot be found.
	ErrNotFound = errors.New("queue: job not found")
	// ErrEmptyName is returned for an empty job name.
	ErrEmptyName = errors.New("queue: job name is empty")
	// ErrInvalidName is returned for an unsafe job name.
	ErrInvalidName = errors.New("queue: invalid job name")
	// ErrInvalidJobID is returned for a malformed job id.
	ErrInvalidJobID = errors.New("queue: invalid job id")
)

// UnknownJobError reports a reserved job with no registered handler.
type UnknownJobError struct {
	Name string
}

func (e *UnknownJobError) Error() string {
	return fmt.Sprintf("queue: no handler registered for %q", e.Name)
}

// PanicError wraps a panic raised by a job handler.
type PanicError struct {
	Value any
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("queue: job handler panicked: %v", e.Value)
}
