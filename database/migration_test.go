package database

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func newTestMigration(name string, calls *[]string) Migration {
	return Migration{
		Name: name,
		Up: func(ctx context.Context, tx *Tx) error {
			*calls = append(*calls, name)
			_, err := tx.Exec(ctx, "CREATE TABLE t_"+name+" (id INTEGER)")
			return err
		},
	}
}

func TestMigratorUpAppliesAndRecords(t *testing.T) {
	db, store := openFake(t, Question{})
	ctx := context.Background()

	var calls []string
	migrations := []Migration{
		newTestMigration("20240101000000_create_users", &calls),
		newTestMigration("20240102000000_add_email", &calls),
	}
	migrator := NewMigrator(db)

	applied, err := migrator.Up(ctx, migrations)
	if err != nil {
		t.Fatalf("Up: %v", err)
	}
	wantNames := []string{migrations[0].Name, migrations[1].Name}
	if !reflect.DeepEqual(applied, wantNames) {
		t.Fatalf("applied = %#v, want %#v", applied, wantNames)
	}
	if !reflect.DeepEqual(calls, wantNames) {
		t.Fatalf("calls = %#v, want %#v", calls, wantNames)
	}
	if !reflect.DeepEqual(store.appliedNames(), wantNames) {
		t.Fatalf("recorded = %#v, want %#v", store.appliedNames(), wantNames)
	}

	recordSQL := "INSERT INTO schema_migrations (version, applied_at) VALUES (?, CURRENT_TIMESTAMP)"
	records := 0
	for _, statement := range store.recordedStatements() {
		if statement == recordSQL {
			records++
		}
	}
	if records != 2 {
		t.Fatalf("record inserts = %d, want 2", records)
	}

	applied, err = migrator.Up(ctx, migrations)
	if err != nil {
		t.Fatalf("second Up: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("second applied = %#v, want none", applied)
	}
	if len(calls) != 2 {
		t.Fatalf("migrations ran again: %#v", calls)
	}
}

func TestMigratorRejectsUnorderedMigrations(t *testing.T) {
	db, store := openFake(t, Question{})
	ctx := context.Background()

	var calls []string
	cases := []struct {
		name       string
		migrations []Migration
	}{
		{"descending", []Migration{
			newTestMigration("b_second", &calls),
			newTestMigration("a_first", &calls),
		}},
		{"duplicate", []Migration{
			newTestMigration("a_same", &calls),
			newTestMigration("a_same", &calls),
		}},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := NewMigrator(db).Up(ctx, testCase.migrations)
			if err == nil || !strings.Contains(err.Error(), "ordered") {
				t.Fatalf("error = %v, want ordering error", err)
			}
		})
	}
	if len(calls) != 0 {
		t.Fatalf("invalid migrations ran: %#v", calls)
	}
	if len(store.recordedStatements()) != 0 {
		t.Fatalf("statements = %#v, want none", store.recordedStatements())
	}
}

func TestMigratorValidatesMigrations(t *testing.T) {
	db, _ := openFake(t, Question{})
	ctx := context.Background()

	cases := []struct {
		name      string
		migration Migration
		want      string
	}{
		{"empty name", Migration{Name: "", Up: func(context.Context, *Tx) error { return nil }}, "name is empty"},
		{"bad character", Migration{Name: "bad name", Up: func(context.Context, *Tx) error { return nil }}, "may only contain"},
		{"nil function", Migration{Name: "001_nil"}, "no Up function"},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := NewMigrator(db).Up(ctx, []Migration{testCase.migration})
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("error = %v, want containing %q", err, testCase.want)
			}
		})
	}
}

func TestMigratorRejectsOlderPendingMigration(t *testing.T) {
	db, store := openFake(t, Question{})
	ctx := context.Background()

	var calls []string
	first := newTestMigration("20240101000000_first", &calls)
	second := newTestMigration("20240102000000_second", &calls)
	migrator := NewMigrator(db)

	if _, err := migrator.Up(ctx, []Migration{second}); err != nil {
		t.Fatalf("first Up: %v", err)
	}
	calls = nil

	applied, err := migrator.Up(ctx, []Migration{first, second})
	if err == nil || !strings.Contains(err.Error(), "older") {
		t.Fatalf("error = %v, want older-than error", err)
	}
	if len(applied) != 0 {
		t.Fatalf("applied = %#v, want none", applied)
	}
	if len(calls) != 0 {
		t.Fatalf("older migration ran: %#v", calls)
	}
	if !reflect.DeepEqual(store.appliedNames(), []string{second.Name}) {
		t.Fatalf("recorded = %#v", store.appliedNames())
	}
}

func TestMigratorRollsBackFailedMigration(t *testing.T) {
	db, store := openFake(t, Question{})
	ctx := context.Background()

	sentinel := errors.New("migration failed")
	var calls []string
	ok := newTestMigration("20240101000000_ok", &calls)
	bad := Migration{
		Name: "20240102000000_bad",
		Up: func(ctx context.Context, tx *Tx) error {
			if _, err := tx.Exec(ctx, "CREATE TABLE t_bad (id INTEGER)"); err != nil {
				return err
			}
			return sentinel
		},
	}

	applied, err := NewMigrator(db).Up(ctx, []Migration{ok, bad})
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want sentinel", err)
	}
	var migrationErr *MigrationError
	if !errors.As(err, &migrationErr) {
		t.Fatalf("error type = %T, want *MigrationError", err)
	}
	if migrationErr.Name != bad.Name || migrationErr.Doing != "apply" {
		t.Fatalf("migration error = %#v", migrationErr)
	}
	if !reflect.DeepEqual(applied, []string{ok.Name}) {
		t.Fatalf("applied = %#v, want only the first", applied)
	}
	if !reflect.DeepEqual(store.appliedNames(), []string{ok.Name}) {
		t.Fatalf("recorded = %#v, want only the first", store.appliedNames())
	}
	for _, statement := range store.recordedStatements() {
		if strings.Contains(statement, "t_bad") {
			t.Fatalf("failed migration leaked statements: %#v", store.recordedStatements())
		}
	}
}

func TestMigratorStatus(t *testing.T) {
	db, _ := openFake(t, Question{})
	ctx := context.Background()

	var calls []string
	migrations := []Migration{
		newTestMigration("20240101000000_create_users", &calls),
		newTestMigration("20240102000000_add_email", &calls),
	}
	migrator := NewMigrator(db)

	versions, err := migrator.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if len(versions) != 0 {
		t.Fatalf("versions = %#v, want none", versions)
	}

	if _, err := migrator.Up(ctx, migrations); err != nil {
		t.Fatalf("Up: %v", err)
	}
	versions, err = migrator.Status(ctx)
	if err != nil {
		t.Fatalf("Status after Up: %v", err)
	}
	if !reflect.DeepEqual(versions, []string{migrations[0].Name, migrations[1].Name}) {
		t.Fatalf("versions = %#v", versions)
	}
}

func TestMigratorEmptyListDoesNothing(t *testing.T) {
	db, store := openFake(t, Question{})
	applied, err := NewMigrator(db).Up(context.Background(), nil)
	if err != nil {
		t.Fatalf("Up: %v", err)
	}
	if len(applied) != 0 {
		t.Fatalf("applied = %#v", applied)
	}
	if len(store.recordedStatements()) != 0 {
		t.Fatalf("statements = %#v, want none", store.recordedStatements())
	}
}

func TestMigratorWithTable(t *testing.T) {
	db, store := openFake(t, Question{})
	ctx := context.Background()

	var calls []string
	var migration = newTestMigration("20240101000000_create_users", &calls)
	migrator := NewMigrator(db).WithTable("custom_migrations")

	if _, err := migrator.Up(ctx, []Migration{migration}); err != nil {
		t.Fatalf("Up: %v", err)
	}
	if !reflect.DeepEqual(store.appliedNames(), []string{migration.Name}) {
		t.Fatalf("recorded = %#v", store.appliedNames())
	}

	foundCreate, foundRecord := false, false
	for _, statement := range store.recordedStatements() {
		if strings.HasPrefix(statement, "CREATE TABLE IF NOT EXISTS custom_migrations ") {
			foundCreate = true
		}
		if strings.HasPrefix(statement, "INSERT INTO custom_migrations ") {
			foundRecord = true
		}
	}
	if !foundCreate || !foundRecord {
		t.Fatalf("custom table statements missing: %#v", store.recordedStatements())
	}

	versions, err := migrator.Status(ctx)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !reflect.DeepEqual(versions, []string{migration.Name}) {
		t.Fatalf("versions = %#v", versions)
	}
}

func TestMigratorRejectsInvalidTable(t *testing.T) {
	db, _ := openFake(t, Question{})
	var calls []string
	migration := newTestMigration("001_first", &calls)

	_, err := NewMigrator(db).WithTable("bad table").Up(context.Background(), []Migration{migration})
	if !errors.Is(err, ErrInvalidIdentifier) {
		t.Fatalf("error = %v, want ErrInvalidIdentifier", err)
	}
}

func TestMigratorNilDB(t *testing.T) {
	ctx := context.Background()
	var migrator *Migrator
	if _, err := migrator.Up(ctx, nil); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("Up error = %v", err)
	}
	if _, err := migrator.Status(ctx); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("Status error = %v", err)
	}
	if _, err := NewMigrator(nil).Up(ctx, nil); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("nil-db Up error = %v", err)
	}
}

func TestMigratorDollarRecord(t *testing.T) {
	db, store := openFake(t, Dollar{})
	ctx := context.Background()

	var calls []string
	migration := newTestMigration("20240101000000_create_users", &calls)
	if _, err := NewMigrator(db).Up(ctx, []Migration{migration}); err != nil {
		t.Fatalf("Up: %v", err)
	}

	want := "INSERT INTO schema_migrations (version, applied_at) VALUES ($1, now())"
	for _, statement := range store.recordedStatements() {
		if statement == want {
			return
		}
	}
	t.Fatalf("record statement %q not found in %#v", want, store.recordedStatements())
}

func TestMigrationValidate(t *testing.T) {
	if err := (Migration{Name: "001_ok", Up: func(context.Context, *Tx) error { return nil }}).Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	if err := (Migration{Name: "-._"}).Validate(); err == nil {
		t.Fatal("Validate accepted a migration without Up")
	}
	if err := (Migration{Name: "bad name", Up: func(context.Context, *Tx) error { return nil }}).Validate(); err == nil {
		t.Fatal("Validate accepted an invalid name")
	}
}

func TestMigrationError(t *testing.T) {
	inner := errors.New("inner")
	err := &MigrationError{Name: "001_first", Doing: "apply", Err: inner}

	if !errors.Is(err, inner) {
		t.Fatal("MigrationError does not unwrap its cause")
	}
	if !strings.Contains(err.Error(), "001_first") || !strings.Contains(err.Error(), "apply") {
		t.Fatalf("Error() = %q", err.Error())
	}
}
