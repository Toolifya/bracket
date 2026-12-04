package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
)

// nilRow returns a *sql.Row that reports ErrNilConnection when scanned. It is
// used by methods called on a nil DB or Tx so they still return *sql.Row.
var nilRowDB = sql.OpenDB(nilConnector{})

func nilRow(ctx context.Context, query string, args ...any) *sql.Row {
	return nilRowDB.QueryRowContext(ctx, query, args...)
}

type nilConnector struct{}

func (nilConnector) Connect(context.Context) (driver.Conn, error) {
	return nil, ErrNilConnection
}

func (nilConnector) Driver() driver.Driver {
	return nilDriver{}
}

type nilDriver struct{}

func (nilDriver) Open(string) (driver.Conn, error) {
	return nil, ErrNilConnection
}
