package cache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetOrLoadCaches(t *testing.T) {
	ctx := context.Background()
	loader := NewLoader(NewMemoryStore())
	var calls atomic.Int64

	load := func(context.Context) (string, error) {
		calls.Add(1)
		return "value", nil
	}
	for index := 0; index < 3; index++ {
		value, err := GetOrLoad(ctx, loader, "key", time.Minute, load)
		if err != nil || value != "value" {
			t.Fatalf("call %d = %q, %v", index, value, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("load calls = %d, want 1", calls.Load())
	}
}

func TestGetOrLoadSingleFlight(t *testing.T) {
	ctx := context.Background()
	loader := NewLoader(NewMemoryStore())
	started := make(chan struct{})
	release := make(chan struct{})
	var calls atomic.Int64

	load := func(context.Context) (string, error) {
		calls.Add(1)
		close(started)
		<-release
		return "value", nil
	}

	const workers = 8
	var group sync.WaitGroup
	results := make([]string, workers)
	errs := make([]error, workers)
	for index := 0; index < workers; index++ {
		group.Add(1)
		go func(index int) {
			defer group.Done()
			results[index], errs[index] = GetOrLoad(ctx, loader, "key", time.Minute, load)
		}(index)
	}

	<-started
	time.Sleep(20 * time.Millisecond)
	close(release)
	group.Wait()

	if calls.Load() != 1 {
		t.Fatalf("load calls = %d, want 1", calls.Load())
	}
	for index := range results {
		if errs[index] != nil || results[index] != "value" {
			t.Fatalf("worker %d = %q, %v", index, results[index], errs[index])
		}
	}
}

func TestGetOrLoadErrorRetries(t *testing.T) {
	ctx := context.Background()
	loader := NewLoader(NewMemoryStore())
	sentinel := errors.New("boom")
	var calls atomic.Int64
	load := func(context.Context) (string, error) {
		calls.Add(1)
		return "", sentinel
	}
	for index := 0; index < 2; index++ {
		if _, err := GetOrLoad(ctx, loader, "key", time.Minute, load); !errors.Is(err, sentinel) {
			t.Fatalf("call %d error = %v", index, err)
		}
	}
	if calls.Load() != 2 {
		t.Fatalf("errors were cached: calls = %d", calls.Load())
	}
}

func TestGetOrLoadValidation(t *testing.T) {
	ctx := context.Background()
	load := func(context.Context) (string, error) { return "", nil }
	if _, err := GetOrLoad[string](ctx, nil, "key", time.Minute, load); !errors.Is(err, ErrNilLoader) {
		t.Fatalf("nil loader = %v", err)
	}
	if _, err := GetOrLoad[string](ctx, NewLoader(nil), "key", time.Minute, load); !errors.Is(err, ErrNilStore) {
		t.Fatalf("nil store = %v", err)
	}
	loader := NewLoader(NewMemoryStore())
	if _, err := GetOrLoad[string](ctx, loader, "key", time.Minute, nil); !errors.Is(err, ErrNilLoadFunc) {
		t.Fatalf("nil load = %v", err)
	}
	if _, err := GetOrLoad[string](nil, loader, "key", time.Minute, load); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context = %v", err)
	}
	if _, err := GetOrLoad[string](ctx, loader, "", time.Minute, load); !errors.Is(err, ErrEmptyKey) {
		t.Fatalf("empty key = %v", err)
	}
}

func TestGetOrLoadWaiterCancel(t *testing.T) {
	loader := NewLoader(NewMemoryStore())
	started := make(chan struct{})
	release := make(chan struct{})
	leaderDone := make(chan error, 1)

	go func() {
		_, err := GetOrLoad(context.Background(), loader, "key", time.Minute, func(context.Context) (string, error) {
			close(started)
			<-release
			return "value", nil
		})
		leaderDone <- err
	}()
	<-started

	waiterCtx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := GetOrLoad(waiterCtx, loader, "key", time.Minute, func(context.Context) (string, error) {
		return "other", nil
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("waiter error = %v", err)
	}

	close(release)
	if err := <-leaderDone; err != nil {
		t.Fatalf("leader error = %v", err)
	}
}

func TestGetOrLoadTypeMismatch(t *testing.T) {
	loader := NewLoader(NewMemoryStore())
	started := make(chan struct{})
	release := make(chan struct{})
	leaderDone := make(chan error, 1)

	go func() {
		_, err := GetOrLoad(context.Background(), loader, "key", time.Minute, func(context.Context) (string, error) {
			close(started)
			<-release
			return "text", nil
		})
		leaderDone <- err
	}()
	<-started

	waiterDone := make(chan error, 1)
	go func() {
		_, err := GetOrLoad(context.Background(), loader, "key", time.Minute, func(context.Context) (int, error) {
			return 0, nil
		})
		waiterDone <- err
	}()
	time.Sleep(20 * time.Millisecond)
	close(release)

	if err := <-leaderDone; err != nil {
		t.Fatalf("leader error = %v", err)
	}
	if err := <-waiterDone; !errors.Is(err, ErrLoaderTypeMismatch) {
		t.Fatalf("waiter error = %v, want ErrLoaderTypeMismatch", err)
	}
}
