package database

import "database/sql"

// knownDrivers lists the drivers registered by drivers bundled in the Go
// standard library distributions (gosqlite, go-sqlite3, purego and friends).
// It is used only to produce a helpful error message.
var knownDrivers = []string{
	"sqlite", "sqlite3", "mysql", "postgres", "pgx", "pgx/v5",
}

func registeredDriver(name string) bool {
	for _, driver := range sql.Drivers() {
		if driver == name {
			return true
		}
	}
	return false
}
