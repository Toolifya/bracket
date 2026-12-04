package event

import (
	"context"
	"fmt"
	"sync"
)

// MaxNameLength bounds event names.
const MaxNameLength = 255

// Handler consumes one event payload. Generated code wraps typed listeners
// with Typed, so handlers never need reflection.
type Handler func(ctx context.Context, payload any) error

// Dispatcher holds listeners by event name. The zero value is ready for use.
type Dispatcher struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

// NewDispatcher creates an empty dispatcher.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{handlers: make(map[string][]Handler)}
}

// Declare adds an event name without listeners. It is idempotent.
func (d *Dispatcher) Declare(name string) error {
	if d == nil {
		return ErrNilDispatcher
	}
	if err := validateName(name); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ensure()
	if _, exists := d.handlers[name]; !exists {
		d.handlers[name] = nil
	}
	return nil
}

// Register appends a listener to the named event. Registering a name for the
// first time also declares it.
func (d *Dispatcher) Register(name string, handler Handler) error {
	if d == nil {
		return ErrNilDispatcher
	}
	if err := validateName(name); err != nil {
		return err
	}
	if handler == nil {
		return ErrNilHandler
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.ensure()
	d.handlers[name] = append(d.handlers[name], handler)
	return nil
}

// Listeners returns the number of listeners registered for name.
func (d *Dispatcher) Listeners(name string) int {
	if d == nil {
		return 0
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	return len(d.handlers[name])
}

// Known reports whether name has been declared or has listeners.
func (d *Dispatcher) Known(name string) bool {
	if d == nil {
		return false
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	_, ok := d.handlers[name]
	return ok
}

// Dispatch calls every listener for name in registration order. It stops at
// the first failure and returns a *ListenerError. A declared event without
// listeners succeeds. An undeclared event returns *UnknownEventError.
func (d *Dispatcher) Dispatch(ctx context.Context, name string, payload any) error {
	if d == nil {
		return ErrNilDispatcher
	}
	if ctx == nil {
		return ErrNilContext
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateName(name); err != nil {
		return err
	}

	d.mu.RLock()
	handlers, known := d.handlers[name]
	snapshot := append([]Handler(nil), handlers...)
	d.mu.RUnlock()
	if !known {
		return &UnknownEventError{Event: name}
	}

	for index, handler := range snapshot {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := call(ctx, name, index, handler, payload); err != nil {
			return &ListenerError{Event: name, Index: index, Err: err}
		}
	}
	return nil
}

func (d *Dispatcher) ensure() {
	if d.handlers == nil {
		d.handlers = make(map[string][]Handler)
	}
}

func call(ctx context.Context, name string, index int, handler Handler, payload any) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = &PanicError{Event: name, Index: index, Value: recovered}
		}
	}()
	return handler(ctx, payload)
}

// Typed adapts a typed listener to Handler. A nil listener yields a nil
// Handler, which Register rejects.
func Typed[T any](listener func(context.Context, T) error) Handler {
	if listener == nil {
		return nil
	}
	return func(ctx context.Context, payload any) error {
		typed, ok := payload.(T)
		if !ok {
			var zero T
			return &TypeMismatchError{
				Value: payload,
				Want:  fmt.Sprintf("%T", zero),
			}
		}
		return listener(ctx, typed)
	}
}

func validateName(name string) error {
	if name == "" {
		return ErrEmptyName
	}
	if len(name) > MaxNameLength {
		return fmt.Errorf("%w: %q exceeds %d bytes", ErrInvalidName, name, MaxNameLength)
	}
	for index := 0; index < len(name); index++ {
		character := name[index]
		switch {
		case character >= 'a' && character <= 'z':
		case character >= 'A' && character <= 'Z':
		case character >= '0' && character <= '9':
		case character == '_', character == '-', character == '.', character == ':':
		default:
			return fmt.Errorf("%w: %q may only contain letters, digits, '_', '-', '.' and ':'", ErrInvalidName, name)
		}
	}
	return nil
}
