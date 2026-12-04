package queue

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sync"

	"github.com/Toolifya/bracket/database"
)

type fakeQueueDB struct {
	mu   sync.Mutex
	rows map[string]fakeQueueRow
	fail bool
}

type fakeQueueRow struct {
	name        string
	payload     string
	attempts    int64
	availableAt int64
	createdAt   int64
	reserved    bool
}

func newFakeQueueDB() *fakeQueueDB {
	return &fakeQueueDB{rows: make(map[string]fakeQueueRow)}
}

func (db *fakeQueueDB) wrap() *database.DB {
	return database.Wrap(sql.OpenDB(fakeQueueConnector{db: db}), database.Question{})
}

func (db *fakeQueueDB) setFail(fail bool) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.fail = fail
}

func (db *fakeQueueDB) put(id string, row fakeQueueRow) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.rows[id] = row
}

func (db *fakeQueueDB) all() []fakeQueueRow {
	db.mu.Lock()
	defer db.mu.Unlock()
	rows := make([]fakeQueueRow, 0, len(db.rows))
	for _, row := range db.rows {
		rows = append(rows, row)
	}
	return rows
}

type fakeQueueConnector struct {
	db *fakeQueueDB
}

func (c fakeQueueConnector) Connect(context.Context) (driver.Conn, error) {
	return &fakeQueueConn{db: c.db}, nil
}

func (fakeQueueConnector) Driver() driver.Driver { return fakeQueueDriver{} }

type fakeQueueDriver struct{}

func (fakeQueueDriver) Open(string) (driver.Conn, error) {
	return nil, errors.New("fake: use fakeQueueConnector")
}

type fakeQueueConn struct {
	db *fakeQueueDB
}

func (*fakeQueueConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("fake: prepare not supported")
}

func (*fakeQueueConn) Close() error { return nil }

func (*fakeQueueConn) Begin() (driver.Tx, error) {
	return fakeQueueTx{}, nil
}

func (*fakeQueueConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return fakeQueueTx{}, nil
}

type fakeQueueTx struct{}

func (fakeQueueTx) Commit() error   { return nil }
func (fakeQueueTx) Rollback() error { return nil }

func (c *fakeQueueConn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	if c.db.fail {
		return nil, errors.New("fake: failure")
	}
	switch query {
	case selectQueue:
		now, err := namedQueueInt(args, 0)
		if err != nil {
			return nil, err
		}
		columns := []string{"id", "name", "payload", "attempts", "available_at", "created_at"}
		var selectedID string
		var selected fakeQueueRow
		for id, row := range c.db.rows {
			if row.reserved || row.availableAt > now {
				continue
			}
			if selectedID == "" || row.createdAt < selected.createdAt || (row.createdAt == selected.createdAt && id < selectedID) {
				selectedID = id
				selected = row
			}
		}
		if selectedID == "" {
			return &fakeQueueRows{columns: columns}, nil
		}
		return &fakeQueueRows{
			columns: columns,
			values:  [][]driver.Value{{selectedID, selected.name, selected.payload, selected.attempts, selected.availableAt, selected.createdAt}},
		}, nil
	case sizeQueue:
		return &fakeQueueRows{columns: []string{"count"}, values: [][]driver.Value{{int64(len(c.db.rows))}}}, nil
	default:
		return nil, fmt.Errorf("fake: unexpected query %q", query)
	}
}

func (c *fakeQueueConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	if c.db.fail {
		return nil, errors.New("fake: failure")
	}
	switch query {
	case createQueue:
		return fakeQueueResult{}, nil
	case insertQueue:
		id, err := namedQueueString(args, 0)
		if err != nil {
			return nil, err
		}
		if _, exists := c.db.rows[id]; exists {
			return nil, errors.New("fake: duplicate id")
		}
		name, err := namedQueueString(args, 1)
		if err != nil {
			return nil, err
		}
		payload, err := namedQueueString(args, 2)
		if err != nil {
			return nil, err
		}
		attempts, err := namedQueueInt(args, 3)
		if err != nil {
			return nil, err
		}
		availableAt, err := namedQueueInt(args, 4)
		if err != nil {
			return nil, err
		}
		createdAt, err := namedQueueInt(args, 5)
		if err != nil {
			return nil, err
		}
		c.db.rows[id] = fakeQueueRow{name: name, payload: payload, attempts: attempts, availableAt: availableAt, createdAt: createdAt}
		return fakeQueueResult{affected: 1}, nil
	case claimQueue:
		id, err := namedQueueString(args, 0)
		if err != nil {
			return nil, err
		}
		row, exists := c.db.rows[id]
		if !exists || row.reserved {
			return fakeQueueResult{}, nil
		}
		row.reserved = true
		row.attempts++
		c.db.rows[id] = row
		return fakeQueueResult{affected: 1}, nil
	case deleteQueue:
		id, err := namedQueueString(args, 0)
		if err != nil {
			return nil, err
		}
		if _, exists := c.db.rows[id]; !exists {
			return fakeQueueResult{}, nil
		}
		delete(c.db.rows, id)
		return fakeQueueResult{affected: 1}, nil
	case releaseQueue:
		availableAt, err := namedQueueInt(args, 0)
		if err != nil {
			return nil, err
		}
		id, err := namedQueueString(args, 1)
		if err != nil {
			return nil, err
		}
		row, exists := c.db.rows[id]
		if !exists || !row.reserved {
			return fakeQueueResult{}, nil
		}
		row.reserved = false
		row.availableAt = availableAt
		c.db.rows[id] = row
		return fakeQueueResult{affected: 1}, nil
	case clearQueue:
		c.db.rows = make(map[string]fakeQueueRow)
		return fakeQueueResult{}, nil
	default:
		return nil, fmt.Errorf("fake: unexpected exec %q", query)
	}
}

type fakeQueueRows struct {
	columns []string
	values  [][]driver.Value
	index   int
}

func (rows *fakeQueueRows) Columns() []string { return rows.columns }
func (rows *fakeQueueRows) Close() error      { return nil }

func (rows *fakeQueueRows) Next(dest []driver.Value) error {
	if rows.index >= len(rows.values) {
		return io.EOF
	}
	copy(dest, rows.values[rows.index])
	rows.index++
	return nil
}

type fakeQueueResult struct {
	affected int64
}

func (fakeQueueResult) LastInsertId() (int64, error) { return 0, nil }
func (result fakeQueueResult) RowsAffected() (int64, error) {
	return result.affected, nil
}

func namedQueueString(args []driver.NamedValue, index int) (string, error) {
	if index >= len(args) {
		return "", fmt.Errorf("fake: missing arg %d", index)
	}
	value, ok := args[index].Value.(string)
	if !ok {
		return "", fmt.Errorf("fake: arg %d is %T, want string", index, args[index].Value)
	}
	return value, nil
}

func namedQueueInt(args []driver.NamedValue, index int) (int64, error) {
	if index >= len(args) {
		return 0, fmt.Errorf("fake: missing arg %d", index)
	}
	value, ok := args[index].Value.(int64)
	if !ok {
		return 0, fmt.Errorf("fake: arg %d is %T, want int64", index, args[index].Value)
	}
	return value, nil
}
