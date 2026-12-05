package middleware

import (
	"context"
	"testing"
	"time"
)

func TestSQLRateLimitStorePurgeAndReset(t *testing.T) {
	state := newRLState()
	store := NewSQLRateLimitStore(newRatelimitDB(state))
	ctx := context.Background()
	if err := store.Ensure(ctx); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	now := time.Unix(1_700_000_000, 0)
	if _, _, err := store.Increment(ctx, "old", now, time.Minute); err != nil {
		t.Fatalf("Increment old: %v", err)
	}
	if _, _, err := store.Increment(ctx, "live", now.Add(2*time.Minute), time.Minute); err != nil {
		t.Fatalf("Increment live: %v", err)
	}

	removed, err := store.Purge(ctx, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1", removed)
	}

	state.mu.Lock()
	_, oldExists := state.rows["old"]
	_, liveExists := state.rows["live"]
	state.mu.Unlock()
	if oldExists {
		t.Fatal("expired window remains")
	}
	if !liveExists {
		t.Fatal("live window was removed")
	}

	if err := store.Reset(ctx, "live"); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	state.mu.Lock()
	_, liveExists = state.rows["live"]
	state.mu.Unlock()
	if liveExists {
		t.Fatal("reset window remains")
	}
}

func TestSQLRateLimitStoreWithExecutor(t *testing.T) {
	store := NewSQLRateLimitStoreWith(newRatelimitDB(newRLState()))
	if store == nil {
		t.Fatal("NewSQLRateLimitStoreWith returned nil")
	}
	if err := store.Ensure(context.Background()); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
}
