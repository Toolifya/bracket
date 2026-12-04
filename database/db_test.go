package database

import (
	"context"
	"database/sql/driver"
	"errors"
	"reflect"
	"testing"
)

func TestDBExecRebindsPlaceholders(t *testing.T) {
	db, store := openFake(t, Dollar{})
	ctx := context.Background()

	if _, err := db.Exec(ctx, "INSERT INTO users (name) VALUES (?)", "Ada"); err != nil {
		t.Fatalf("Exec: %v", err)
	}

	statements := store.recordedStatements()
	if len(statements) != 1 || statements[0] != "INSERT INTO users (name) VALUES ($1)" {
		t.Fatalf("statements = %#v", statements)
	}
	want := []driver.Value{"Ada"}
	if got := store.recordedArgs()[0]; !reflect.DeepEqual(got, want) {
		t.Fatalf("args = %#v, want %#v", got, want)
	}
}

func TestDBQueryRow(t *testing.T) {
	db, store := openFake(t, Dollar{})
	store.seed("SELECT id, name FROM users WHERE id = $1", []string{"id", "name"},
		[]driver.Value{int64(7), "Ada"})

	var (
		id   int
		name string
	)
	if err := db.QueryRow(context.Background(), "SELECT id, name FROM users WHERE id = ?", 7).Scan(&id, &name); err != nil {
		t.Fatalf("Scan: %v", err)
	}
	if id != 7 || name != "Ada" {
		t.Fatalf("row = %d, %q", id, name)
	}
}

func TestDBQuery(t *testing.T) {
	db, store := openFake(t, Question{})
	store.seed("SELECT id FROM users ORDER BY id", []string{"id"},
		[]driver.Value{int64(1)},
		[]driver.Value{int64(2)})

	rows, err := db.Query(context.Background(), "SELECT id FROM users ORDER BY id")
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("Scan: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows.Err: %v", err)
	}
	if !reflect.DeepEqual(ids, []int{1, 2}) {
		t.Fatalf("ids = %#v", ids)
	}
}

func TestDBBuilders(t *testing.T) {
	db, store := openFake(t, Question{})
	ctx := context.Background()

	insert := InsertInto("users").Columns("name").Values("Ada")
	if _, err := db.ExecBuilder(ctx, insert); err != nil {
		t.Fatalf("ExecBuilder: %v", err)
	}
	if got := store.recordedStatements()[0]; got != "INSERT INTO users (name) VALUES (?)" {
		t.Fatalf("statement = %q", got)
	}

	store.seed("SELECT * FROM users WHERE (id = ?)", []string{"id"}, []driver.Value{int64(1)})
	row, err := db.QueryRowBuilder(ctx, Table("users").WhereEq("id", 1))
	if err != nil {
		t.Fatalf("QueryRowBuilder: %v", err)
	}
	var id int
	if err := row.Scan(&id); err != nil {
		t.Fatalf("Scan: %v", err)
	}

	if _, err := db.ExecBuilder(ctx, nil); !errors.Is(err, ErrNilBuilder) {
		t.Fatalf("nil builder error = %v", err)
	}
}

func TestTransactionCommits(t *testing.T) {
	db, store := openFake(t, Question{})

	err := db.Transaction(context.Background(), func(ctx context.Context, tx *Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO notes (body) VALUES (?)", "hello")
		return err
	})
	if err != nil {
		t.Fatalf("Transaction: %v", err)
	}

	statements := store.recordedStatements()
	if len(statements) != 1 || statements[0] != "INSERT INTO notes (body) VALUES (?)" {
		t.Fatalf("statements = %#v", statements)
	}
}

func TestTransactionRollsBackOnError(t *testing.T) {
	db, store := openFake(t, Question{})
	sentinel := errors.New("boom")

	err := db.Transaction(context.Background(), func(ctx context.Context, tx *Tx) error {
		if _, err := tx.Exec(ctx, "INSERT INTO notes (body) VALUES (?)", "hello"); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("error = %v, want sentinel", err)
	}
	if statements := store.recordedStatements(); len(statements) != 0 {
		t.Fatalf("statements = %#v, want none", statements)
	}
}

func TestTransactionRollsBackOnPanic(t *testing.T) {
	db, store := openFake(t, Question{})

	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("panic did not propagate")
			}
		}()
		_ = db.Transaction(context.Background(), func(ctx context.Context, tx *Tx) error {
			_, _ = tx.Exec(ctx, "INSERT INTO notes (body) VALUES (?)", "hello")
			panic("boom")
		})
	}()

	if statements := store.recordedStatements(); len(statements) != 0 {
		t.Fatalf("statements = %#v, want none", statements)
	}
}

func TestTransactionRejectsNilFunction(t *testing.T) {
	db, _ := openFake(t, Question{})
	if err := db.Transaction(context.Background(), nil); err == nil {
		t.Fatal("Transaction succeeded with a nil function")
	}
}

func TestNilDB(t *testing.T) {
	var db *DB
	ctx := context.Background()

	if _, err := db.Exec(ctx, "SELECT 1"); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("Exec error = %v", err)
	}
	if _, err := db.Query(ctx, "SELECT 1"); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("Query error = %v", err)
	}
	var value int
	if err := db.QueryRow(ctx, "SELECT 1").Scan(&value); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("QueryRow error = %v", err)
	}
	if err := db.Transaction(ctx, func(context.Context, *Tx) error { return nil }); !errors.Is(err, ErrNilConnection) {
		t.Fatalf("Transaction error = %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("Close error = %v", err)
	}
	if db.Std() != nil {
		t.Fatal("Std() is not nil")
	}
	if db.Dialect() == nil {
		t.Fatal("Dialect() is nil")
	}
}

func TestWrapRejectsNilPool(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Wrap did not panic")
		}
	}()
	Wrap(nil, Question{})
}

func TestOpenUnknownDriver(t *testing.T) {
	if _, err := Open("bracket-missing-driver", "", nil); err == nil {
		t.Fatal("Open succeeded with an unknown driver")
	}
}

func TestDBPing(t *testing.T) {
	db, _ := openFake(t, Question{})
	if err := db.PingContext(context.Background()); err != nil {
		t.Fatalf("PingContext: %v", err)
	}
}
