package cache

import (
	"context"
	"errors"
	"testing"
	"time"
)

type plainStore struct{}

func (plainStore) Get(context.Context, string) ([]byte, bool, error) { return nil, false, nil }
func (plainStore) Set(context.Context, string, []byte, time.Duration) error {
	return nil
}
func (plainStore) Delete(context.Context, string) (bool, error) { return false, nil }
func (plainStore) Clear(context.Context) error                  { return nil }

func TestMemoryStoreDeletePrefix(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	for _, key := range []string{"user:1", "user:2", "post:1", "a%b", "a_b", "a!b"} {
		if err := store.Set(ctx, key, []byte("value"), 0); err != nil {
			t.Fatal(err)
		}
	}

	removed, err := DeletePrefix(ctx, store, "user:")
	if err != nil || removed != 2 {
		t.Fatalf("DeletePrefix = %d, %v", removed, err)
	}
	for _, key := range []string{"user:1", "user:2"} {
		if _, ok, _ := store.Get(ctx, key); ok {
			t.Errorf("%s was not removed", key)
		}
	}
	if _, ok, _ := store.Get(ctx, "post:1"); !ok {
		t.Error("unrelated key was removed")
	}

	// Prefix matching is literal: % is not a wildcard.
	if removed, err := DeletePrefix(ctx, store, "a%"); err != nil || removed != 1 {
		t.Fatalf("wildcard prefix = %d, %v", removed, err)
	}
	if _, ok, _ := store.Get(ctx, "a_b"); !ok {
		t.Error("a_b was removed by a%")
	}
	if _, ok, _ := store.Get(ctx, "a!b"); !ok {
		t.Error("a!b was removed by a%")
	}
}

func TestDeletePrefixValidation(t *testing.T) {
	ctx := context.Background()
	if _, err := DeletePrefix(ctx, nil, "x"); !errors.Is(err, ErrNilStore) {
		t.Fatalf("nil store = %v", err)
	}
	store := NewMemoryStore()
	if _, err := DeletePrefix(nil, store, "x"); !errors.Is(err, ErrNilContext) {
		t.Fatalf("nil context = %v", err)
	}
	if _, err := DeletePrefix(ctx, store, ""); !errors.Is(err, ErrEmptyKey) {
		t.Fatalf("empty prefix = %v", err)
	}
	if _, err := DeletePrefix(ctx, plainStore{}, "x"); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("unsupported = %v", err)
	}
	var nilStore *MemoryStore
	if _, err := nilStore.DeletePrefix(ctx, "x"); !errors.Is(err, ErrNilStore) {
		t.Fatalf("nil receiver = %v", err)
	}
}

func TestSQLStoreDeletePrefix(t *testing.T) {
	ctx := context.Background()
	fake := newFakeDB()
	store := NewSQLStore(fake.wrap())
	if err := store.Ensure(ctx); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"user:1", "user:2", "post:1"} {
		if err := store.Set(ctx, key, []byte("value"), 0); err != nil {
			t.Fatal(err)
		}
	}

	removed, err := DeletePrefix(ctx, store, "user:")
	if err != nil || removed != 2 {
		t.Fatalf("DeletePrefix = %d, %v", removed, err)
	}
	if _, ok, _ := store.Get(ctx, "user:1"); ok {
		t.Error("user:1 was not removed")
	}
	if _, ok, _ := store.Get(ctx, "post:1"); !ok {
		t.Error("post:1 was removed")
	}
}
