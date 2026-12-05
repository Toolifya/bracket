// Package database provides a thin, context-aware layer over database/sql,
// pure SQL builders, row scanning and a forward-only migration runner. It never
// registers a driver itself; applications choose and import their own database
// driver.
//
// Builders emit ? placeholders and never touch a connection. DB and Tx rebind
// those placeholders for the configured dialect and carry the caller's context
// through every call. Dialects cover SQLite and standard SQL (Question),
// PostgreSQL (Dollar), MySQL (Backtick) and SQL Server (Bracket). Get and All
// scan rows into structs or scalars and are the only helpers that use
// reflection.
package database
