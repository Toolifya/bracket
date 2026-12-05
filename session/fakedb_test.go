package session

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/Toolifya/bracket/database"
)

type fakeDB struct {
	mu       sync.Mutex
	sessions map[string]fakeSession
}

type fakeSession struct {
	data      string
	expiresAt time.Time
}

func newFakeDB() *fakeDB {
	return &fakeDB{sessions: make(map[string]fakeSession)}
}

func (db *fakeDB) wrap() *database.DB {
	connector := fakeConnector{db: db}
	return database.Wrap(sql.OpenDB(connector), database.Question{})
}

type fakeConnector struct {
	db *fakeDB
}

func (c fakeConnector) Connect(context.Context) (driver.Conn, error) {
	return &fakeConn{db: c.db}, nil
}

func (fakeConnector) Driver() driver.Driver { return fakeDriver{} }

type fakeDriver struct{}

func (fakeDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("fake: use fakeConnector")
}

type fakeConn struct {
	db *fakeDB
}

func (*fakeConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("fake: prepare not supported")
}

func (*fakeConn) Close() error { return nil }

func (*fakeConn) Begin() (driver.Tx, error) {
	return nil, errors.New("fake: transactions not supported")
}

func (c *fakeConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if query != loadSession {
		return nil, fmt.Errorf("fake: unexpected query %q", query)
	}
	id, err := namedString(args, 0)
	if err != nil {
		return nil, err
	}
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	row, ok := c.db.sessions[id]
	if !ok {
		return &fakeRows{columns: []string{"data", "expires_at"}}, nil
	}
	return &fakeRows{
		columns: []string{"data", "expires_at"},
		values:  [][]driver.Value{{row.data, row.expiresAt.Unix()}},
	}, nil
}

func (c *fakeConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	switch query {
	case "CREATE TABLE IF NOT EXISTS " + sessionsTable + " (id VARCHAR(64) PRIMARY KEY, data TEXT NOT NULL, expires_at BIGINT NOT NULL)":
		return fakeResult{}, nil
	case updateSession:
		id, err := namedString(args, 2)
		if err != nil {
			return nil, err
		}
		row, ok := c.db.sessions[id]
		if !ok {
			return fakeResult{}, nil
		}
		row.data, err = namedString(args, 0)
		if err != nil {
			return nil, err
		}
		expiresUnix, err := namedInt(args, 1)
		if err != nil {
			return nil, err
		}
		row.expiresAt = time.Unix(expiresUnix, 0).UTC()
		c.db.sessions[id] = row
		return fakeResult{affected: 1}, nil
	case insertSession:
		id, err := namedString(args, 0)
		if err != nil {
			return nil, err
		}
		if _, exists := c.db.sessions[id]; exists {
			return nil, errors.New("fake: duplicate session")
		}
		data, err := namedString(args, 1)
		if err != nil {
			return nil, err
		}
		expiresUnix, err := namedInt(args, 2)
		if err != nil {
			return nil, err
		}
		c.db.sessions[id] = fakeSession{data: data, expiresAt: time.Unix(expiresUnix, 0).UTC()}
		return fakeResult{affected: 1}, nil
	case deleteSession:
		id, err := namedString(args, 0)
		if err != nil {
			return nil, err
		}
		_, ok := c.db.sessions[id]
		delete(c.db.sessions, id)
		if ok {
			return fakeResult{affected: 1}, nil
		}
		return fakeResult{}, nil
	case purgeSessions:
		now := args[0].Value.(int64)
		removed := int64(0)
		for id, row := range c.db.sessions {
			if row.expiresAt.Unix() <= now {
				delete(c.db.sessions, id)
				removed++
			}
		}
		return fakeResult{affected: removed}, nil
	default:
		return nil, fmt.Errorf("fake: unexpected exec %q", query)
	}
}

func (db *fakeDB) put(id, data string, expiresAt time.Time) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.sessions[id] = fakeSession{data: data, expiresAt: expiresAt}
}

func (db *fakeDB) get(id string) (fakeSession, bool) {
	db.mu.Lock()
	defer db.mu.Unlock()
	row, ok := db.sessions[id]
	return row, ok
}

type fakeRows struct {
	columns []string
	values  [][]driver.Value
	index   int
}

func (r *fakeRows) Columns() []string { return r.columns }

func (r *fakeRows) Close() error { return nil }

func (r *fakeRows) Next(dest []driver.Value) error {
	if r.index >= len(r.values) {
		return io.EOF
	}
	copy(dest, r.values[r.index])
	r.index++
	return nil
}

type fakeResult struct {
	affected int64
}

func (fakeResult) LastInsertId() (int64, error) { return 0, nil }

func (r fakeResult) RowsAffected() (int64, error) { return r.affected, nil }

func namedString(args []driver.NamedValue, index int) (string, error) {
	if index >= len(args) {
		return "", fmt.Errorf("fake: missing arg %d", index)
	}
	value, ok := args[index].Value.(string)
	if !ok {
		return "", fmt.Errorf("fake: arg %d is %T, want string", index, args[index].Value)
	}
	return value, nil
}

func namedInt(args []driver.NamedValue, index int) (int64, error) {
	if index >= len(args) {
		return 0, fmt.Errorf("fake: missing arg %d", index)
	}
	value, ok := args[index].Value.(int64)
	if !ok {
		return 0, fmt.Errorf("fake: arg %d is %T, want int64", index, args[index].Value)
	}
	return value, nil
}
