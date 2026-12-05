package session

import (
	"context"
	"testing"
	"time"
)

func TestSQLStorePurge(t *testing.T) {
	ctx := context.Background()
	fake := newFakeDB()
	store := NewSQLStore(fake.wrap())
	now := time.Unix(1_000, 0)
	store.now = func() time.Time { return now }
	if err := store.Ensure(ctx); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	fake.put("expired", `{"a":1}`, now.Add(-time.Minute))
	fake.put("live", `{"b":2}`, now.Add(time.Minute))

	removed, err := store.Purge(ctx)
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}
	if _, ok := fake.get("expired"); ok {
		t.Fatal("expired session remains")
	}
	if _, ok := fake.get("live"); !ok {
		t.Fatal("live session was removed")
	}
}

func TestSQLStoreWithExecutor(t *testing.T) {
	fake := newFakeDB()
	store := NewSQLStoreWith(fake.wrap())
	if store == nil {
		t.Fatal("NewSQLStoreWith returned nil")
	}
	if err := store.Ensure(context.Background()); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
}
