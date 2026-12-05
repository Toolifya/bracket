package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
)

type ScanAddress struct {
	City string `db:"city"`
}

type scanUser struct {
	ScanAddress
	ID      int            `db:"id"`
	Name    string         `db:"name"`
	Email   string         `json:"email"`
	Active  bool           `db:"active"`
	Note    sql.NullString `db:"note"`
	Pointer *int           `db:"pointer"`
	Deleted string         `db:"-"`
}

func TestAllScansStructs(t *testing.T) {
	db, store := openFake(t, Question{})
	const query = "SELECT id, name, email, active, note, pointer, deleted, city FROM users"
	store.seed(query,
		[]string{"id", "name", "email", "active", "note", "pointer", "deleted", "city"},
		[]driver.Value{int64(1), "Ada", "ada@example.com", true, "note", int64(7), "ignored", "London"},
		[]driver.Value{int64(2), "Grace", "grace@example.com", false, nil, nil, "ignored", "Arlington"},
	)

	var users []scanUser
	if err := All(context.Background(), db, &users, query); err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("users = %d, want 2", len(users))
	}
	first := users[0]
	if first.ID != 1 || first.Name != "Ada" || first.Email != "ada@example.com" || !first.Active {
		t.Fatalf("first = %+v", first)
	}
	if first.Note.String != "note" || !first.Note.Valid {
		t.Fatalf("note = %+v", first.Note)
	}
	if first.Pointer == nil || *first.Pointer != 7 {
		t.Fatalf("pointer = %v", first.Pointer)
	}
	if first.City != "London" {
		t.Fatalf("city = %q", first.City)
	}
	if first.Deleted != "" {
		t.Fatalf("db:- field was filled: %q", first.Deleted)
	}
	if users[1].Note.Valid || users[1].Pointer != nil {
		t.Fatalf("second nullable fields = %+v, %v", users[1].Note, users[1].Pointer)
	}
}

func TestGetScansFirstRow(t *testing.T) {
	db, store := openFake(t, Question{})
	const query = "SELECT id, name FROM users WHERE id = ?"
	store.seed(query,
		[]string{"id", "name"},
		[]driver.Value{int64(1), "Ada"},
		[]driver.Value{int64(2), "Grace"},
	)

	var user scanUser
	if err := Get(context.Background(), db, &user, query, 1); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if user.ID != 1 || user.Name != "Ada" {
		t.Fatalf("user = %+v", user)
	}
}

func TestGetNoRows(t *testing.T) {
	db, store := openFake(t, Question{})
	const query = "SELECT id FROM users WHERE id = ?"
	store.seed(query, []string{"id"})

	var user scanUser
	if err := Get(context.Background(), db, &user, query, 1); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("err = %v, want sql.ErrNoRows", err)
	}
}

func TestGetScalar(t *testing.T) {
	db, store := openFake(t, Question{})
	const query = "SELECT COUNT(*) FROM users"
	store.seed(query, []string{"count"}, []driver.Value{int64(3)})

	var count int
	if err := Get(context.Background(), db, &count, query); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if count != 3 {
		t.Fatalf("count = %d", count)
	}
}

func TestAllScalars(t *testing.T) {
	db, store := openFake(t, Question{})
	const query = "SELECT id FROM users"
	store.seed(query, []string{"id"}, []driver.Value{int64(1)}, []driver.Value{int64(2)})

	var ids []int
	if err := All(context.Background(), db, &ids, query); err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Fatalf("ids = %v", ids)
	}
}

func TestAllScansPointerSlice(t *testing.T) {
	db, store := openFake(t, Question{})
	const query = "SELECT id, name FROM users"
	store.seed(query, []string{"id", "name"}, []driver.Value{int64(1), "Ada"})

	var users []*scanUser
	if err := All(context.Background(), db, &users, query); err != nil {
		t.Fatalf("All: %v", err)
	}
	if len(users) != 1 || users[0].ID != 1 || users[0].Name != "Ada" {
		t.Fatalf("users = %+v", users)
	}
}

func TestScanCaseInsensitiveColumn(t *testing.T) {
	db, store := openFake(t, Question{})
	const query = "SELECT ID, NAME FROM users"
	store.seed(query, []string{"ID", "NAME"}, []driver.Value{int64(1), "Ada"})

	var user scanUser
	if err := Get(context.Background(), db, &user, query); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if user.ID != 1 || user.Name != "Ada" {
		t.Fatalf("user = %+v", user)
	}
}

func TestScanUnsupportedDest(t *testing.T) {
	db, _ := openFake(t, Question{})
	ctx := context.Background()
	if err := Get(ctx, db, nil, "SELECT 1"); !errors.Is(err, ErrUnsupportedDest) {
		t.Fatalf("nil dest err = %v", err)
	}
	if err := Get(ctx, db, scanUser{}, "SELECT 1"); !errors.Is(err, ErrUnsupportedDest) {
		t.Fatalf("non-pointer dest err = %v", err)
	}
	var user scanUser
	if err := All(ctx, db, &user, "SELECT 1"); !errors.Is(err, ErrUnsupportedDest) {
		t.Fatalf("non-slice dest err = %v", err)
	}
	if err := All(ctx, db, user, "SELECT 1"); !errors.Is(err, ErrUnsupportedDest) {
		t.Fatalf("non-pointer slice err = %v", err)
	}
}

func TestScanNilExecutor(t *testing.T) {
	var db *DB
	if err := Get(context.Background(), db, &scanUser{}, "SELECT 1"); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("err = %v, want ErrNilConnection", err)
	}
}
