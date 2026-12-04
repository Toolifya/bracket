package event

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

func TestTypedDispatchOrder(t *testing.T) {
	ctx := context.Background()
	dispatcher := NewDispatcher()
	var order []string

	if err := dispatcher.Declare("user.registered"); err != nil {
		t.Fatalf("Declare: %v", err)
	}
	if err := dispatcher.Register("user.registered", Typed(func(ctx context.Context, name string) error {
		order = append(order, "first:"+name)
		return nil
	})); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := dispatcher.Register("user.registered", Typed(func(ctx context.Context, name string) error {
		order = append(order, "second:"+name)
		return nil
	})); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if got := dispatcher.Listeners("user.registered"); got != 2 {
		t.Errorf("Listeners = %d", got)
	}
	if err := dispatcher.Dispatch(ctx, "user.registered", "ada"); err != nil {
		t.Fatalf("Dispatch: %v", err)
	}
	if got := strings.Join(order, ","); got != "first:ada,second:ada" {
		t.Errorf("order = %q", got)
	}
}

func TestDispatchUnknownAndEmpty(t *testing.T) {
	ctx := context.Background()
	dispatcher := NewDispatcher()
	dispatcher.Declare("known")

	if err := dispatcher.Dispatch(ctx, "known", nil); err != nil {
		t.Errorf("declared event without listeners = %v", err)
	}
	err := dispatcher.Dispatch(ctx, "missing", nil)
	if !errors.Is(err, ErrUnknownEvent) {
		t.Fatalf("unknown error = %v", err)
	}
	var unknown *UnknownEventError
	if !errors.As(err, &unknown) || unknown.Event != "missing" {
		t.Fatalf("unknown = %#v", unknown)
	}
	if dispatcher.Known("missing") {
		t.Error("missing is known")
	}
	if !dispatcher.Known("known") {
		t.Error("known is not known")
	}
}

func TestValidation(t *testing.T) {
	ctx := context.Background()
	valid := func(context.Context, string) error { return nil }

	var nilDispatcher *Dispatcher
	if err := nilDispatcher.Register("x", Typed(valid)); !errors.Is(err, ErrNilDispatcher) {
		t.Errorf("nil Register = %v", err)
	}
	if err := nilDispatcher.Declare("x"); !errors.Is(err, ErrNilDispatcher) {
		t.Errorf("nil Declare = %v", err)
	}
	if err := nilDispatcher.Dispatch(ctx, "x", nil); !errors.Is(err, ErrNilDispatcher) {
		t.Errorf("nil Dispatch = %v", err)
	}

	dispatcher := NewDispatcher()
	if err := dispatcher.Register("", Typed(valid)); !errors.Is(err, ErrEmptyName) {
		t.Errorf("empty = %v", err)
	}
	if err := dispatcher.Register("bad name", Typed(valid)); !errors.Is(err, ErrInvalidName) {
		t.Errorf("invalid = %v", err)
	}
	long := strings.Repeat("a", MaxNameLength+1)
	if err := dispatcher.Register(long, Typed(valid)); !errors.Is(err, ErrInvalidName) {
		t.Errorf("long = %v", err)
	}
	if err := dispatcher.Register("x", nil); !errors.Is(err, ErrNilHandler) {
		t.Errorf("nil handler = %v", err)
	}
	if err := dispatcher.Register("x", Typed[string](nil)); !errors.Is(err, ErrNilHandler) {
		t.Errorf("nil typed handler = %v", err)
	}
	if err := dispatcher.Dispatch(nil, "x", nil); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := dispatcher.Dispatch(canceled, "x", nil); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled = %v", err)
	}
}

func TestDispatchErrors(t *testing.T) {
	ctx := context.Background()
	sentinel := errors.New("boom")
	dispatcher := NewDispatcher()
	dispatcher.Register("failure", func(context.Context, any) error { return sentinel })
	err := dispatcher.Dispatch(ctx, "failure", nil)
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v", err)
	}
	var listener *ListenerError
	if !errors.As(err, &listener) || listener.Index != 0 || listener.Event != "failure" {
		t.Fatalf("listener error = %#v", listener)
	}

	dispatcher.Register("panic", func(context.Context, any) error { panic("bad") })
	err = dispatcher.Dispatch(ctx, "panic", nil)
	var panicked *PanicError
	if !errors.As(err, &panicked) || panicked.Value != "bad" || panicked.Event != "panic" {
		t.Fatalf("panic error = %v (%#v)", err, panicked)
	}
}

func TestTypeMismatch(t *testing.T) {
	dispatcher := NewDispatcher()
	if err := dispatcher.Register("number", Typed(func(context.Context, int) error { return nil })); err != nil {
		t.Fatal(err)
	}
	err := dispatcher.Dispatch(context.Background(), "number", "one")
	if !errors.Is(err, ErrTypeMismatch) {
		t.Fatalf("error = %v", err)
	}
	var mismatch *TypeMismatchError
	if !errors.As(err, &mismatch) || mismatch.Want != "int" {
		t.Fatalf("mismatch = %#v", mismatch)
	}
}

func TestZeroValueAndSnapshot(t *testing.T) {
	ctx := context.Background()
	var dispatcher Dispatcher
	second := false
	if err := dispatcher.Register("x", func(context.Context, any) error {
		return dispatcher.Register("x", func(context.Context, any) error {
			second = true
			return nil
		})
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	if err := dispatcher.Dispatch(ctx, "x", nil); err != nil {
		t.Fatalf("first Dispatch: %v", err)
	}
	if second {
		t.Fatal("listener registered during dispatch ran in the same dispatch")
	}
	if err := dispatcher.Dispatch(ctx, "x", nil); err != nil {
		t.Fatalf("second Dispatch: %v", err)
	}
	if !second {
		t.Fatal("listener registered during dispatch did not run later")
	}
}

func TestConcurrentDispatchAndRegister(t *testing.T) {
	ctx := context.Background()
	dispatcher := NewDispatcher()
	var calls atomic.Int64
	sentinel := fmt.Errorf("done")
	if err := dispatcher.Register("x", func(context.Context, any) error {
		calls.Add(1)
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	for index := 0; index < 8; index++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for count := 0; count < 100; count++ {
				if err := dispatcher.Dispatch(ctx, "x", nil); err != nil && !errors.Is(err, sentinel) {
					t.Errorf("Dispatch: %v", err)
					return
				}
				if err := dispatcher.Register("x", func(context.Context, any) error {
					calls.Add(1)
					return nil
				}); err != nil {
					t.Errorf("Register: %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if calls.Load() < 800 {
		t.Fatalf("calls = %d", calls.Load())
	}
	if got := dispatcher.Listeners("x"); got != 801 {
		t.Fatalf("Listeners = %d", got)
	}
}
