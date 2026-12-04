package database

import "errors"

// ErrNilBuilder is returned when a nil builder reaches DB or Tx.
var ErrNilBuilder = errors.New("database: builder is nil")

// ErrNoCondition protects destructive statements. Update and Delete refuse
// to touch every row unless All is called.
var ErrNoCondition = errors.New("database: update or delete requires a where clause; call All to affect every row")

// ErrNilConnection is returned when a DB or Tx is used without a connection.
var ErrNilConnection = errors.New("database: connection is nil")

// MigrationError wraps a failure with the migration that caused it.
type MigrationError struct {
	Name  string
	Doing string // "apply", "record" or "lock"
	Err   error
}

// Error implements error.
func (e *MigrationError) Error() string {
	return "database: migration " + e.Name + ": " + e.Doing + ": " + e.Err.Error()
}

// Unwrap exposes the underlying error.
func (e *MigrationError) Unwrap() error {
	return e.Err
}
