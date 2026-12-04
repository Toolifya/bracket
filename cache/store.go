package cache

import (
	"context"
	"encoding/json"
	"time"
)

// MaxKeyLength is the maximum key size accepted by cache stores. It matches
// the SQL schema's VARCHAR(255) column.
const MaxKeyLength = 255

// Store persists byte values with an optional TTL. A ttl <= 0 means the value
// does not expire. Get returns false when key is absent or expired.
type Store interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) (bool, error)
	Clear(ctx context.Context) error
}

// GetJSON reads key and decodes its JSON value into a new T.
func GetJSON[T any](ctx context.Context, store Store, key string) (T, bool, error) {
	var value T
	if store == nil {
		return value, false, ErrNilStore
	}
	payload, ok, err := store.Get(ctx, key)
	if err != nil || !ok {
		return value, false, err
	}
	if err := json.Unmarshal(payload, &value); err != nil {
		return value, false, err
	}
	return value, true, nil
}

// SetJSON encodes value as JSON and stores it with ttl.
func SetJSON[T any](ctx context.Context, store Store, key string, value T, ttl time.Duration) error {
	if store == nil {
		return ErrNilStore
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return store.Set(ctx, key, payload, ttl)
}

func contextError(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return ctx.Err()
}

func validateKey(key string) error {
	if key == "" {
		return ErrEmptyKey
	}
	if len(key) > MaxKeyLength {
		return ErrKeyTooLong
	}
	return nil
}

func expiry(now time.Time, ttl time.Duration) time.Time {
	if ttl <= 0 {
		return time.Time{}
	}
	return now.Add(ttl)
}
