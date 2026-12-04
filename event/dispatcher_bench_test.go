package event

import (
	"context"
	"testing"
)

type benchPayload struct {
	Email string
}

func BenchmarkDispatcherDispatch(b *testing.B) {
	dispatcher := NewDispatcher()
	if err := dispatcher.Declare("user.registered"); err != nil {
		b.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if err := dispatcher.Register("user.registered", Typed(func(context.Context, *benchPayload) error {
			return nil
		})); err != nil {
			b.Fatal(err)
		}
	}
	ctx := context.Background()
	payload := &benchPayload{Email: "ada@example.com"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := dispatcher.Dispatch(ctx, "user.registered", payload); err != nil {
			b.Fatal(err)
		}
	}
}
