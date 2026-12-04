package session

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"
)

func TestMemoryStoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2024, 3, 4, 12, 0, 0, 0, time.UTC)
	store := NewMemoryStore()
	store.now = func() time.Time { return now }

	data := Data{
		"user":  "ada",
		"roles": []any{"admin", "editor"},
		"meta":  map[string]any{"tenant": "acme"},
	}
	if err := store.Save(ctx, "id", data, now.Add(time.Hour)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data["user"] = "changed"
	loaded, found, err := store.Load(ctx, "id")
	if err != nil || !found {
		t.Fatalf("Load = %v, %v", found, err)
	}
	if loaded["user"] != "ada" {
		t.Errorf("stored data was aliased: %#v", loaded)
	}
	loaded["user"] = "again"
	again, _, err := store.Load(ctx, "id")
	if err != nil || again["user"] != "ada" {
		t.Fatalf("returned data was aliased: %#v, %v", again, err)
	}
	if !reflect.DeepEqual(again["roles"], []any{"admin", "editor"}) {
		t.Errorf("roles = %#v", again["roles"])
	}
}

func TestMemoryStoreExpiryAndDelete(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2024, 3, 4, 12, 0, 0, 0, time.UTC)
	store := NewMemoryStore()
	store.now = func() time.Time { return now }
	if err := store.Save(ctx, "id", Data{"user": "ada"}, now.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	now = now.Add(time.Minute)
	if _, found, err := store.Load(ctx, "id"); err != nil || found {
		t.Fatalf("expired Load = %v, %v", found, err)
	}
	if err := store.Save(ctx, "id", Data{"user": "ada"}, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := store.Delete(ctx, "id"); err != nil {
		t.Fatal(err)
	}
	if _, found, _ := store.Load(ctx, "id"); found {
		t.Fatal("deleted session was found")
	}
}

func TestMemoryStoreRejectsUnsupportedValues(t *testing.T) {
	store := NewMemoryStore()
	err := store.Save(context.Background(), "id", Data{"bad": make(chan int)}, time.Now().Add(time.Hour))
	if err == nil {
		t.Fatal("Save accepted a channel")
	}
}

func TestStoreErrors(t *testing.T) {
	ctx := context.Background()
	var store *MemoryStore
	if _, _, err := store.Load(ctx, "id"); !errors.Is(err, ErrNilStore) {
		t.Errorf("Load = %v", err)
	}
	if err := store.Save(ctx, "id", nil, time.Now()); !errors.Is(err, ErrNilStore) {
		t.Errorf("Save = %v", err)
	}
	if err := store.Delete(ctx, "id"); !errors.Is(err, ErrNilStore) {
		t.Errorf("Delete = %v", err)
	}
	if _, _, err := NewMemoryStore().Load(nil, "id"); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil ctx Load = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := NewMemoryStore().Load(canceled, "id"); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled Load = %v", err)
	}
}

func TestSQLStoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := newFakeDB()
	store := NewSQLStore(fake.wrap())
	now := time.Date(2024, 3, 4, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }
	if err := store.Ensure(ctx); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	data := Data{"user": "ada", "roles": []any{"admin"}}
	if err := store.Save(ctx, "id", data, now.Add(time.Hour)); err != nil {
		t.Fatalf("Save: %v", err)
	}
	loaded, found, err := store.Load(ctx, "id")
	if err != nil || !found {
		t.Fatalf("Load = %v, %v", found, err)
	}
	if loaded["user"] != "ada" {
		t.Errorf("user = %#v", loaded["user"])
	}
	data["user"] = "changed"
	loaded["user"] = "again"
	stored, _, err := store.Load(ctx, "id")
	if err != nil || stored["user"] != "ada" {
		t.Fatalf("stored aliasing = %#v, %v", stored, err)
	}

	if err := store.Save(ctx, "id", Data{"user": "grace"}, now.Add(2*time.Hour)); err != nil {
		t.Fatalf("overwrite Save: %v", err)
	}
	updated, _, err := store.Load(ctx, "id")
	if err != nil || updated["user"] != "grace" {
		t.Fatalf("updated = %#v, %v", updated, err)
	}

	if err := store.Delete(ctx, "id"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, found, err := store.Load(ctx, "id"); err != nil || found {
		t.Fatalf("deleted Load = %v, %v", found, err)
	}
}

func TestSQLStoreExpiryAndMalformedData(t *testing.T) {
	ctx := context.Background()
	fake := newFakeDB()
	store := NewSQLStore(fake.wrap())
	now := time.Date(2024, 3, 4, 12, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }
	fake.put("expired", `{"user":"ada"}`, now)
	if _, found, err := store.Load(ctx, "expired"); err != nil || found {
		t.Fatalf("expired Load = %v, %v", found, err)
	}
	if _, ok := fake.get("expired"); ok {
		t.Error("expired row was not deleted")
	}
	fake.put("broken", "{", now.Add(time.Hour))
	if _, _, err := store.Load(ctx, "broken"); err == nil {
		t.Fatal("malformed data was accepted")
	}
}

func TestSQLStoreErrors(t *testing.T) {
	ctx := context.Background()
	var store *SQLStore
	if err := store.Ensure(ctx); !errors.Is(err, ErrNilStore) {
		t.Errorf("Ensure = %v", err)
	}
	if _, _, err := store.Load(ctx, "id"); !errors.Is(err, ErrNilStore) {
		t.Errorf("Load = %v", err)
	}
	if err := store.Save(ctx, "id", nil, time.Now()); !errors.Is(err, ErrNilStore) {
		t.Errorf("Save = %v", err)
	}
	if err := store.Delete(ctx, "id"); !errors.Is(err, ErrNilStore) {
		t.Errorf("Delete = %v", err)
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := NewSQLStore(newFakeDB().wrap()).Ensure(canceled); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled Ensure = %v", err)
	}
}
