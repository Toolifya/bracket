package cache

import (
	"context"
	"testing"
	"time"
)

func BenchmarkMemoryStoreGet(b *testing.B) {
	store := NewMemoryStore()
	ctx := context.Background()
	if err := store.Set(ctx, "key", []byte("value"), time.Minute); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		value, found, err := store.Get(ctx, "key")
		if err != nil || !found || string(value) != "value" {
			b.Fatalf("Get = %q, %v, %v", value, found, err)
		}
	}
}

func BenchmarkMemoryStoreSet(b *testing.B) {
	store := NewMemoryStore()
	ctx := context.Background()
	value := []byte("value")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := store.Set(ctx, "key", value, time.Minute); err != nil {
			b.Fatal(err)
		}
	}
}
