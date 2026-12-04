package cache

import (
	"context"
	"sync"
	"time"
)

type loadCall struct {
	done  chan struct{}
	value any
	err   error
}

// Loader coordinates single-flight cache fills for a Store.
type Loader struct {
	Store Store

	mu    sync.Mutex
	calls map[string]*loadCall
}

// NewLoader creates a loader around store.
func NewLoader(store Store) *Loader {
	return &Loader{Store: store, calls: make(map[string]*loadCall)}
}

// GetOrLoad returns the cached value for key. On a miss it calls load once and
// stores the JSON result with ttl. Concurrent misses for the same key share one
// load call. A cache write failure is ignored so a cache outage does not fail
// the request.
func GetOrLoad[T any](ctx context.Context, loader *Loader, key string, ttl time.Duration, load func(context.Context) (T, error)) (T, error) {
	var zero T
	if loader == nil {
		return zero, ErrNilLoader
	}
	if loader.Store == nil {
		return zero, ErrNilStore
	}
	if load == nil {
		return zero, ErrNilLoadFunc
	}
	if err := contextError(ctx); err != nil {
		return zero, err
	}
	if err := validateKey(key); err != nil {
		return zero, err
	}

	if value, ok, err := GetJSON[T](ctx, loader.Store, key); err != nil {
		return zero, err
	} else if ok {
		return value, nil
	}

	loader.mu.Lock()
	if call, exists := loader.calls[key]; exists {
		loader.mu.Unlock()
		return waitForLoad[T](ctx, call)
	}
	call := &loadCall{done: make(chan struct{})}
	loader.calls[key] = call
	loader.mu.Unlock()

	value, err := load(ctx)
	if err != nil {
		call.err = err
	} else {
		call.value = value
		_ = SetJSON(ctx, loader.Store, key, value, ttl)
	}

	loader.mu.Lock()
	delete(loader.calls, key)
	loader.mu.Unlock()
	close(call.done)
	return value, err
}

func waitForLoad[T any](ctx context.Context, call *loadCall) (T, error) {
	var zero T
	select {
	case <-ctx.Done():
		return zero, ctx.Err()
	case <-call.done:
	}
	if call.err != nil {
		return zero, call.err
	}
	value, ok := call.value.(T)
	if !ok {
		return zero, ErrLoaderTypeMismatch
	}
	return value, nil
}
