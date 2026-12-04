package database

import (
	"context"
	"database/sql"

	_ "embed"
)

// Tx is a transaction handle. It implements Executor, so repositories written
// against Executor keep working inside a transaction.
type Tx struct {
	sql     *sql.Tx
	dialect Dialect
}

// Dialect returns the dialect used for rebinding.
func (tx *Tx) Dialect() Dialect {
	return tx.dialect
}

// Std exposes the underlying transaction.
func (tx *Tx) Std() *sql.Tx {
	return tx.sql
}

// Exec runs a statement written with ? placeholders.
func (tx *Tx) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	if err := checkTx(tx); err != nil {
		return nil, err
	}
	return tx.sql.ExecContext(ctx, Rebind(query, tx.dialect), args...)
}

// Query runs a statement written with ? placeholders.
func (tx *Tx) Query(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	if err := checkTx(tx); err != nil {
		return nil, err
	}
	return tx.sql.QueryContext(ctx, Rebind(query, tx.dialect), args...)
}

// QueryRow runs a statement written with ? placeholders.
func (tx *Tx) QueryRow(ctx context.Context, query string, args ...any) *sql.Row {
	if tx == nil || tx.sql == nil {
		return nilRow(ctx, query, args...)
	}
	return tx.sql.QueryRowContext(ctx, Rebind(query, tx.dialect), args...)
}

// ExecBuilder builds b and executes it inside the transaction.
func (tx *Tx) ExecBuilder(ctx context.Context, b Builder) (sql.Result, error) {
	query, args, err := Query(b)
	if err != nil {
		return nil, err
	}
	return tx.Exec(ctx, query, args...)
}

// QueryBuilder builds b and runs it inside the transaction.
func (tx *Tx) QueryBuilder(ctx context.Context, b Builder) (*sql.Rows, error) {
	query, args, err := Query(b)
	if err != nil {
		return nil, err
	}
	return tx.Query(ctx, query, args...)
}

// Commit commits the transaction.
func (tx *Tx) Commit() error {
	if err := checkTx(tx); err != nil {
		return err
	}
	return tx.sql.Commit()
}

// Rollback aborts the transaction. Rolling back a finished transaction is not
// an error.
func (tx *Tx) Rollback() error {
	if err := checkTx(tx); err != nil {
		return err
	}
	return tx.sql.Rollback()
}

func checkTx(tx *Tx) error {
	if tx == nil || tx.sql == nil {
		return ErrNilConnection
	}
	return nil
}
