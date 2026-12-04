package main

import (
	"context"

	"github.com/Toolifya/bracket/database"
)

// CreateUsers creates the example users table. The name is the migration
// version: it contains only letters, digits, '_', '-' and '.'.
//
//bracket:migration 20241203000000_create_users
func CreateUsers(ctx context.Context, tx *database.Tx) error {
	_, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE
	)`)
	return err
}
