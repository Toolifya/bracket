package database

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestMigrateFromEnv(t *testing.T) {
	store := newFakeStore()
	dsn := fmt.Sprintf("env-%d", fakeDSNs.Add(1))
	fakeStores.Store(dsn, store)
	t.Cleanup(func() { fakeStores.Delete(dsn) })

	t.Setenv("DATABASE_DRIVER", fakeDriverName)
	t.Setenv("DATABASE_DSN", dsn)
	t.Setenv("DATABASE_DIALECT", "question")

	var calls []string
	migrations := []Migration{newTestMigration("0001_init", &calls)}

	applied, err := MigrateFromEnv(context.Background(), migrations)
	if err != nil {
		t.Fatalf("MigrateFromEnv: %v", err)
	}
	if !reflect.DeepEqual(applied, []string{"0001_init"}) {
		t.Fatalf("applied = %#v", applied)
	}
	if !reflect.DeepEqual(store.appliedNames(), []string{"0001_init"}) {
		t.Fatalf("recorded = %#v", store.appliedNames())
	}
}

func TestMigrateFromEnvErrors(t *testing.T) {
	t.Setenv("DATABASE_DSN", "")
	if _, err := MigrateFromEnv(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "DATABASE_DSN") {
		t.Fatalf("missing dsn = %v", err)
	}

	t.Setenv("DATABASE_DSN", "memory")
	t.Setenv("DATABASE_DIALECT", "oracle")
	if _, err := MigrateFromEnv(context.Background(), nil); err == nil || !strings.Contains(err.Error(), "DATABASE_DIALECT") {
		t.Fatalf("bad dialect = %v", err)
	}
}
