package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Executor is the statement surface shared by DB and Tx. Repositories accept
// Executor so the same code runs inside and outside a transaction.
type Executor interface {
	Exec(ctx context.Context, query string, args ...any) (sql.Result, error)
	Query(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) *sql.Row
}

// DB is a thin, context-aware wrapper around *sql.DB. It never registers a
// driver; the application imports the driver it needs before calling Open.
type DB struct {
	sql     *sql.DB
	dialect Dialect
}

// Open opens a connection pool for driverName and dsn. The driver must be
// imported by the application. Open does not connect; database/sql connects
// lazily on the first statement.
func Open(driverName, dsn string, dialect Dialect) (*DB, error) {
	conn, err := sql.Open(driverName, dsn)
	if err != nil {
		if !registeredDriver(driverName) {
			return nil, fmt.Errorf("database: driver %q is not registered (known drivers: %s); import its driver package before Open: %w", driverName, strings.Join(knownDrivers, ", "), err)
		}
		return nil, err
	}
	return Wrap(conn, dialect), nil
}

// Wrap adapts an existing connection pool.
func Wrap(conn *sql.DB, dialect Dialect) *DB {
	if conn == nil {
		panic("database: Wrap called with a nil *sql.DB")
	}
	return &DB{sql: conn, dialect: normalizeDialect(dialect)}
}

// Dialect returns the dialect used for rebinding.
func (db *DB) Dialect() Dialect {
	if db == nil {
		return normalizeDialect(nil)
	}
	return db.dialect
}

// Std exposes the underlying connection pool.
func (db *DB) Std() *sql.DB {
	if db == nil {
		return nil
	}
	return db.sql
}

// Close closes the underlying pool.
func (db *DB) Close() error {
	if db == nil || db.sql == nil {
		return nil
	}
	return db.sql.Close()
}

// PingContext verifies the connection is usable.
func (db *DB) PingContext(ctx context.Context) error {
	if err := checkDB(db); err != nil {
		return err
	}
	return db.sql.PingContext(ctx)
}

// Exec runs a statement written with ? placeholders and returns its result.
func (db *DB) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if err := checkDB(db); err != nil {
		return nil, err
	}
	return db.sql.ExecContext(ctx, Rebind(query, db.dialect), args...)
}

// Query runs a statement written with ? placeholders and returns its rows.
func (db *DB) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if err := checkDB(db); err != nil {
		return nil, err
	}
	return db.sql.QueryContext(ctx, Rebind(query, db.dialect), args...)
}

// QueryRow runs a statement written with ? placeholders and returns one row.
// A nil DB yields a row that reports ErrNilConnection.
func (db *DB) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	if db == nil || db.sql == nil {
		return nilRow(ctx, query, args...)
	}
	return db.sql.QueryRowContext(ctx, Rebind(query, db.dialect), args...)
}

// ExecBuilder builds b and executes it.
func (db *DB) ExecBuilder(ctx context.Context, b Builder) (sql.Result, error) {
	query, args, err := Query(b)
	if err != nil {
		return nil, err
	}
	return db.Exec(ctx, query, args...)
}

// QueryBuilder builds b and runs it.
func (db *DB) QueryBuilder(ctx context.Context, b Builder) (*sql.Rows, error) {
	query, args, err := Query(b)
	if err != nil {
		return nil, err
	}
	return db.Query(ctx, query, args...)
}

// QueryRowBuilder builds b and returns a single row.
func (db *DB) QueryRowBuilder(ctx context.Context, b Builder) (*sql.Row, error) {
	query, args, err := Query(b)
	if err != nil {
		return nil, err
	}
	return db.QueryRow(ctx, query, args...), nil
}

// Transaction runs fn inside a transaction. A returned error or a panic rolls
// back; anything else commits. The panic is re-raised after the rollback so
// the HTTP recovery middleware can still see it.
func (db *DB) Transaction(ctx context.Context, fn func(ctx context.Context, tx *Tx) error) error {
	if err := checkDB(db); err != nil {
		return err
	}
	if fn == nil {
		return errors.New("database: transaction function is nil")
	}
	sqlTx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("database: begin: %w", err)
	}

	tx := &Tx{sql: sqlTx, dialect: db.dialect}
	completed := false
	defer func() {
		if !completed {
			_ = sqlTx.Rollback()
		}
	}()

	if err := fn(ctx, tx); err != nil {
		_ = sqlTx.Rollback()
		completed = true
		return err
	}
	if err := sqlTx.Commit(); err != nil {
		completed = true
		return fmt.Errorf("database: commit: %w", err)
	}
	completed = true
	return nil
}

func checkDB(db *DB) error {
	if db == nil || db.sql == nil {
		return ErrNilConnection
	}
	return nil
}
