package database

import (
	"context"
	"errors"
	"testing"
)

func TestMigratorRejectsInvalidTableInStatus(t *testing.T) {
	db, _ := openFake(t, Question{})
	migrator := NewMigrator(db).WithTable("schema_migrations; DROP TABLE users")
	if _, err := migrator.Status(context.Background()); !errors.Is(err, ErrInvalidIdentifier) {
		t.Fatalf("Status error = %v, want ErrInvalidIdentifier", err)
	}
	if _, err := migrator.Up(context.Background(), nil); !errors.Is(err, ErrInvalidIdentifier) {
		t.Fatalf("Up error = %v, want ErrInvalidIdentifier", err)
	}
}
