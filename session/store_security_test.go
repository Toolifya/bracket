package session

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
	if err := store.Save(ctx, "live", Data{"a": 1}, now.Add(time.Minute)); err != nil {
		t.Fatalf("Save live: %v", err)
	}
	if err := store.Save(ctx, "expired", Data{"b": 2}, now.Add(-time.Second)); err != nil {
		t.Fatalf("Save expired: %v", err)
	}

	removed, err := store.Purge(ctx)
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, ok, _ := store.Load(ctx, "live"); !ok {
		t.Fatal("live session removed")
	}
	if _, ok, _ := store.Load(ctx, "expired"); ok {
		t.Fatal("expired session remains")
	}
}
