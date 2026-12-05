package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStorePurge(t *testing.T) {
	store := NewMemoryStore()
	now := time.Unix(1_000, 0)
	store.now = func() time.Time { return now }
	ctx := context.Background()
	if err := store.Set(ctx, "live", []byte("x"), time.Minute); err != nil {
		t.Fatalf("Set live: %v", err)
	}
	if err := store.Set(ctx, "expired", []byte("y"), time.Second); err != nil {
		t.Fatalf("Set expired: %v", err)
	}
	now = now.Add(2 * time.Second)

	removed, err := store.Purge(ctx)
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, ok, _ := store.Get(ctx, "live"); !ok {
		t.Fatal("live entry removed")
	}
	if _, ok, _ := store.Get(ctx, "expired"); ok {
		t.Fatal("expired entry remains")
	}
}
