package cache

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestMemoryStoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	original := []byte("değer")

	if err := store.Set(ctx, "user:1", original, 0); err != nil {
		t.Fatalf("Set: %v", err)
	}
	original[0] = 'X'

	got, ok, err := store.Get(ctx, "user:1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !ok || string(got) != "değer" {
		t.Fatalf("Get = %q, %v", got, ok)
	}
	got[0] = 'Y'
	again, _, _ := store.Get(ctx, "user:1")
	if string(again) != "değer" {
		t.Fatalf("stored value changed to %q", again)
	}

	deleted, err := store.Delete(ctx, "user:1")
	if err != nil || !deleted {
		t.Fatalf("Delete = %v, %v", deleted, err)
	}
	deleted, err = store.Delete(ctx, "user:1")
	if err != nil || deleted {
		t.Fatalf("second Delete = %v, %v", deleted, err)
	}
}

func TestMemoryStoreExpiry(t *testing.T) {
	ctx := context.Background()
	now := time.Unix(1_000, 0)
	store := NewMemoryStore()
	store.now = func() time.Time { return now }

	if err := store.Set(ctx, "short", []byte("v"), time.Second); err != nil {
		t.Fatal(err)
	}
	if err := store.Set(ctx, "forever", []byte("v"), 0); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := store.Get(ctx, "short"); !ok {
		t.Fatal("short value should exist before expiry")
	}
	now = now.Add(time.Second)
	if _, ok, _ := store.Get(ctx, "short"); ok {
		t.Fatal("short value still exists after expiry")
	}
	if _, ok, _ := store.Get(ctx, "forever"); !ok {
		t.Fatal("forever value expired")
	}

	if err := store.Clear(ctx); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := store.Get(ctx, "forever"); ok {
		t.Fatal("Clear did not remove entries")
	}
}

func TestMemoryStoreValidation(t *testing.T) {
	ctx := context.Background()
	var nilStore *MemoryStore
	if _, _, err := nilStore.Get(ctx, "x"); !errors.Is(err, ErrNilStore) {
		t.Errorf("nil Get = %v", err)
	}
	store := NewMemoryStore()
	if _, _, err := store.Get(nil, "x"); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	if _, _, err := store.Get(ctx, ""); !errors.Is(err, ErrEmptyKey) {
		t.Errorf("empty key = %v", err)
	}
	if _, _, err := store.Get(ctx, strings.Repeat("x", MaxKeyLength+1)); !errors.Is(err, ErrKeyTooLong) {
		t.Errorf("long key = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := store.Get(canceled, "x"); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled = %v", err)
	}
}

func TestJSONHelpers(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	type payload struct {
		Name string `json:"name"`
	}
	if err := SetJSON(ctx, store, "p", payload{Name: "Ada"}, time.Minute); err != nil {
		t.Fatalf("SetJSON: %v", err)
	}
	got, ok, err := GetJSON[payload](ctx, store, "p")
	if err != nil || !ok || got.Name != "Ada" {
		t.Fatalf("GetJSON = %#v, %v, %v", got, ok, err)
	}
	if _, ok, err := GetJSON[payload](ctx, store, "missing"); err != nil || ok {
		t.Fatalf("missing = %v, %v", ok, err)
	}
	if err := store.Set(ctx, "bad", []byte("{"), 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := GetJSON[payload](ctx, store, "bad"); err == nil {
		t.Fatal("invalid JSON did not fail")
	}
	if err := SetJSON(ctx, store, "chan", make(chan int), 0); err == nil {
		t.Fatal("unsupported JSON value did not fail")
	}
}

func TestMemoryValueBytes(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore()
	value := []byte{0, 1, 2, 255}
	if err := store.Set(ctx, "binary", value, 0); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.Get(ctx, "binary")
	if err != nil || !ok || !bytes.Equal(got, value) {
		t.Fatalf("binary value = %v, %v, %v", got, ok, err)
	}
}
