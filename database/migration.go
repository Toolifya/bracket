package database

import (
	"context"
	"fmt"
	"strings"
)

// Migration is one versioned schema change. Migrations are forward-only: every
// name is applied exactly once, in ascending order.
type Migration struct {
	// Name is the version, usually a timestamp prefix plus a description.
	Name string
	// Up applies the change inside tx. Returning an error rolls everything back.
	Up func(ctx context.Context, tx *Tx) error
}

// Validate reports whether the migration can run.
func (m Migration) Validate() error {
	if err := validMigrationName(m.Name); err != nil {
		return err
	}
	if m.Up == nil {
		return fmt.Errorf("database: migration %s has no Up function", m.Name)
	}
	return nil
}

// validMigrationName accepts letters, digits, '_', '-' and '.'.
func validMigrationName(name string) error {
	if name == "" {
		return fmt.Errorf("database: migration name is empty")
	}
	for i := 0; i < len(name); i++ {
		c := name[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		case c == '_', c == '-', c == '.':
		default:
			return fmt.Errorf("database: migration name %q may only contain letters, digits, '_', '-' and '.'", name)
		}
	}
	return nil
}

// Migrator applies migrations and records each applied version. The record
// lives in the schema_migrations table.
type Migrator struct {
	db       *DB
	table    string
	tableErr error
}

// NewMigrator returns a migrator for db.
func NewMigrator(db *DB) *Migrator {
	return &Migrator{db: db, table: "schema_migrations"}
}

// WithTable overrides the tracking table name. An invalid identifier is
// remembered and returned by Up and Status.
func (m *Migrator) WithTable(table string) *Migrator {
	if strings.TrimSpace(table) != "" {
		m.table = table
		m.tableErr = checkIdentifiers("migration table", table)
	}
	return m
}

// validate checks the connection and the configured tracking table.
func (m *Migrator) validate() error {
	if m == nil || m.db == nil {
		return ErrNilConnection
	}
	if m.tableErr != nil {
		return m.tableErr
	}
	return checkIdentifiers("migration table", m.table)
}

// Up applies every migration that has not been applied yet and returns their
// names in order. Migrations that were already applied are skipped, so a
// second call returns an empty slice.
//
// Each migration runs in its own transaction together with its record, so a
// failure leaves neither the schema change nor the version behind. Pending
// migrations older than the highest applied version are rejected: history is
// append-only.
func (m *Migrator) Up(ctx context.Context, migrations []Migration) ([]string, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	if len(migrations) == 0 {
		return nil, nil
	}
	previous := ""
	for _, migration := range migrations {
		if err := migration.Validate(); err != nil {
			return nil, err
		}
		if previous != "" && migration.Name <= previous {
			return nil, fmt.Errorf("database: migrations must be ordered by name: %s follows %s", migration.Name, previous)
		}
		previous = migration.Name
	}

	if err := m.ensureTable(ctx); err != nil {
		return nil, err
	}

	applied, err := m.appliedVersions(ctx)
	if err != nil {
		return nil, err
	}

	highest := ""
	for version := range applied {
		if version > highest {
			highest = version
		}
	}

	var pending []Migration
	for _, migration := range migrations {
		if applied[migration.Name] {
			continue
		}
		if highest != "" && migration.Name < highest {
			return nil, fmt.Errorf("database: migration %s is older than the applied version %s", migration.Name, highest)
		}
		pending = append(pending, migration)
	}
	if len(pending) == 0 {
		return nil, nil
	}

	appliedNames := make([]string, 0, len(pending))
	for _, migration := range pending {
		if err := m.applyOne(ctx, migration); err != nil {
			return appliedNames, err
		}
		appliedNames = append(appliedNames, migration.Name)
	}
	return appliedNames, nil
}

// Status returns the applied versions in ascending order.
func (m *Migrator) Status(ctx context.Context) ([]string, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	if err := m.ensureTable(ctx); err != nil {
		return nil, err
	}
	rows, err := m.db.Query(ctx,
		"SELECT version FROM "+m.table+" ORDER BY version")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var versions []string
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return versions, err
		}
		versions = append(versions, version)
	}
	return versions, rows.Err()
}

// appliedVersions reads the tracking table into a set.
func (m *Migrator) appliedVersions(ctx context.Context) (map[string]bool, error) {
	if err := m.validate(); err != nil {
		return nil, err
	}
	rows, err := m.db.Query(ctx, "SELECT version FROM "+m.table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := make(map[string]bool)
	for rows.Next() {
		var version string
		if err := rows.Scan(&version); err != nil {
			return nil, err
		}
		applied[version] = true
	}
	return applied, rows.Err()
}

// applyOne runs one migration and its record in a single transaction.
func (m *Migrator) applyOne(ctx context.Context, migration Migration) error {
	err := m.db.Transaction(ctx, func(ctx context.Context, tx *Tx) error {
		if err := migration.Up(ctx, tx); err != nil {
			return &MigrationError{Name: migration.Name, Doing: "apply", Err: err}
		}
		record, err := buildRecord(m.table, migration.Name, tx.dialect)
		if err != nil {
			return &MigrationError{Name: migration.Name, Doing: "record", Err: err}
		}
		if _, err := tx.ExecBuilder(ctx, record); err != nil {
			return &MigrationError{Name: migration.Name, Doing: "record", Err: err}
		}
		return nil
	})
	return err
}

// buildRecord builds the INSERT that records version. The timestamp is a
// dialect expression rather than a bound argument so the table stays portable.
func buildRecord(table, version string, dialect Dialect) (Builder, error) {
	if err := checkIdentifiers("migration table", table); err != nil {
		return nil, err
	}
	query := "INSERT INTO " + table + " (version, applied_at) VALUES (?, " + nowExpression(dialect) + ")"
	return staticBuilder{query: query, args: []any{version}}, nil
}

// ensureTable creates the tracking table when it does not exist yet.
func (m *Migrator) ensureTable(ctx context.Context) error {
	if err := m.validate(); err != nil {
		return err
	}
	_, err := m.db.Exec(ctx,
		"CREATE TABLE IF NOT EXISTS "+m.table+" (version TEXT PRIMARY KEY, applied_at TIMESTAMP NOT NULL)")
	return err
}

// nowExpression returns the dialect-specific timestamp expression.
func nowExpression(dialect Dialect) string {
	switch normalizeDialect(dialect).(type) {
	case Dollar, *Dollar:
		return "now()"
	case Bracket, *Bracket:
		return "SYSUTCDATETIME()"
	default:
		return "CURRENT_TIMESTAMP"
	}
}

// staticBuilder adapts an already built statement to Builder.
type staticBuilder struct {
	query string
	args  []any
}

func (b staticBuilder) Build() (string, []any, error) {
	return b.query, b.args, nil
}
