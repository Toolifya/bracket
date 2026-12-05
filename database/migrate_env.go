package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
)

// MigrateFromEnv opens a database from environment variables, applies pending
// migrations and closes the pool. It is meant for a small application-level
// command such as "go run ./cmd/migrate".
//
//	DATABASE_DRIVER   driver name (default "sqlite")
//	DATABASE_DSN      required connection string
//	DATABASE_DIALECT  "question" (default), "sqlite", "mysql" / "backtick",
//	                  "dollar" / "postgres" / "postgresql", or
//	                  "sqlserver" / "mssql" / "bracket"
//
// The driver must be imported (and registered) by the application.
func MigrateFromEnv(ctx context.Context, migrations []Migration) ([]string, error) {
	dsn := strings.TrimSpace(os.Getenv("DATABASE_DSN"))
	if dsn == "" {
		return nil, errors.New("database: DATABASE_DSN is required")
	}
	driver := strings.TrimSpace(os.Getenv("DATABASE_DRIVER"))
	if driver == "" {
		driver = "sqlite"
	}
	dialect, err := dialectFromEnv(os.Getenv("DATABASE_DIALECT"))
	if err != nil {
		return nil, err
	}
	db, err := Open(driver, dsn, dialect)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	return NewMigrator(db).Up(ctx, migrations)
}

func dialectFromEnv(value string) (Dialect, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "question", "sqlite":
		return Question{}, nil
	case "mysql", "backtick":
		return Backtick{}, nil
	case "dollar", "postgres", "postgresql":
		return Dollar{}, nil
	case "sqlserver", "mssql", "bracket":
		return Bracket{}, nil
	default:
		return nil, fmt.Errorf("database: unknown DATABASE_DIALECT %q", value)
	}
}
