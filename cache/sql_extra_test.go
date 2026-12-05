package cache

import (
	"context"
	"testing"
	"time"
)

func TestSQLStorePurgeAndLen(t *testing.T) {
	ctx := context.Background()
	fake := newFakeDB()
	store := NewSQLStore(fake.wrap())
	now := time.Unix(1_000, 0)
	store.now = func() time.Time { return now }
	if err := store.Ensure(ctx); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if err := store.Set(ctx, "live", []byte("x"), time.Minute); err != nil {
		t.Fatalf("Set live: %v", err)
	}
	if err := store.Set(ctx, "forever", []byte("y"), 0); err != nil {
		t.Fatalf("Set forever: %v", err)
	}
	fake.put("expired", "eA==", now.Add(-time.Second).Unix())

	removed, err := store.Purge(ctx)
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, exists := fake.get("expired"); exists {
		t.Fatal("expired row remains")
	}
	if _, exists := fake.get("forever"); !exists {
		t.Fatal("forever row was removed")
	}

	count, err := store.Len(ctx)
	if err != nil {
		t.Fatalf("Len: %v", err)
	}
	if count != 2 {
		t.Fatalf("Len = %d, want 2", count)
	}
}

func TestSQLStoreWithExecutor(t *testing.T) {
	store := NewSQLStoreWith(newFakeDB().wrap())
	if store == nil {
		t.Fatal("NewSQLStoreWith returned nil")
	}
	if err := store.Ensure(context.Background()); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
}
