package cache

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Toolifya/bracket/database"
)

func TestSQLStoreRoundTrip(t *testing.T) {
	ctx := context.Background()
	fake := newFakeDB()
	store := NewSQLStore(fake.wrap())
	store.now = func() time.Time { return time.Unix(1_000, 0) }

	if err := store.Ensure(ctx); err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if err := store.Set(ctx, "a", []byte("first"), 0); err != nil {
		t.Fatalf("Set insert: %v", err)
	}
	if err := store.Set(ctx, "a", []byte("second"), time.Minute); err != nil {
		t.Fatalf("Set update: %v", err)
	}
	if err := store.Set(ctx, "forever", []byte("x"), 0); err != nil {
		t.Fatal(err)
	}
	got, ok, err := store.Get(ctx, "a")
	if err != nil || !ok || string(got) != "second" {
		t.Fatalf("Get = %q, %v, %v", got, ok, err)
	}
	if _, ok, err := store.Get(ctx, "missing"); err != nil || ok {
		t.Fatalf("missing = %v, %v", ok, err)
	}

	store.now = func() time.Time { return time.Unix(1_061, 0) }
	if _, ok, err := store.Get(ctx, "a"); err != nil || ok {
		t.Fatalf("expired = %v, %v", ok, err)
	}
	if _, exists := fake.get("a"); exists {
		t.Fatal("expired row was not deleted")
	}
	if _, ok, _ := store.Get(ctx, "forever"); !ok {
		t.Fatal("forever expired")
	}

	deleted, err := store.Delete(ctx, "forever")
	if err != nil || !deleted {
		t.Fatalf("Delete = %v, %v", deleted, err)
	}
	if deleted, err := store.Delete(ctx, "forever"); err != nil || deleted {
		t.Fatalf("second Delete = %v, %v", deleted, err)
	}
	if err := store.Clear(ctx); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if len(fake.all()) != 0 {
		t.Fatalf("Clear left rows: %#v", fake.all())
	}
}

func TestSQLStoreErrors(t *testing.T) {
	ctx := context.Background()
	var nilStore *SQLStore
	if err := nilStore.Ensure(ctx); !errors.Is(err, ErrNilStore) {
		t.Errorf("nil Ensure = %v", err)
	}
	store := NewSQLStore(newFakeDB().wrap())
	if err := store.Set(nil, "x", nil, 0); !errors.Is(err, ErrNilContext) {
		t.Errorf("nil context = %v", err)
	}
	if err := store.Set(ctx, "", nil, 0); !errors.Is(err, ErrEmptyKey) {
		t.Errorf("empty key = %v", err)
	}
	fake := newFakeDB()
	fake.mu.Lock()
	fake.fail = true
	fake.mu.Unlock()
	failing := NewSQLStore(fake.wrap())
	if err := failing.Ensure(ctx); err == nil {
		t.Error("Ensure succeeded with a failing database")
	}
	if _, _, err := failing.Get(ctx, "x"); err == nil {
		t.Error("Get succeeded with a failing database")
	}
}

func TestSQLStoreCorruptValue(t *testing.T) {
	ctx := context.Background()
	fake := newFakeDB()
	fake.put("bad", "not-base64", 0)
	store := NewSQLStore(fake.wrap())
	if _, _, err := store.Get(ctx, "bad"); err == nil {
		t.Fatal("corrupt value did not fail")
	}
}

type fakeDB struct {
	mu   sync.Mutex
	rows map[string]fakeRow
	fail bool
}

type fakeRow struct {
	value     string
	expiresAt int64
}

func newFakeDB() *fakeDB {
	return &fakeDB{rows: make(map[string]fakeRow)}
}

func (db *fakeDB) wrap() *database.DB {
	return database.Wrap(sql.OpenDB(fakeConnector{db: db}), database.Question{})
}

func (db *fakeDB) put(key, value string, expiresAt int64) {
	db.mu.Lock()
	defer db.mu.Unlock()
	db.rows[key] = fakeRow{value: value, expiresAt: expiresAt}
}

func (db *fakeDB) get(key string) (fakeRow, bool) {
	db.mu.Lock()
	defer db.mu.Unlock()
	row, ok := db.rows[key]
	return row, ok
}

func (db *fakeDB) all() []fakeRow {
	db.mu.Lock()
	defer db.mu.Unlock()
	rows := make([]fakeRow, 0, len(db.rows))
	for _, row := range db.rows {
		rows = append(rows, row)
	}
	return rows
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
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	if c.db.fail {
		return nil, errors.New("fake: failure")
	}
	if query == countCache {
		return &fakeRows{columns: []string{"count"}, values: [][]driver.Value{{int64(len(c.db.rows))}}}, nil
	}
	if query != getCache {
		return nil, fmt.Errorf("fake: unexpected query %q", query)
	}
	key, err := namedString(args, 0)
	if err != nil {
		return nil, err
	}
	row, ok := c.db.rows[key]
	if !ok {
		return &fakeRows{columns: []string{"value", "expires_at"}}, nil
	}
	return &fakeRows{
		columns: []string{"value", "expires_at"},
		values:  [][]driver.Value{{row.value, row.expiresAt}},
	}, nil
}

func (c *fakeConn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c.db.mu.Lock()
	defer c.db.mu.Unlock()
	if c.db.fail {
		return nil, errors.New("fake: failure")
	}
	switch query {
	case "CREATE TABLE IF NOT EXISTS " + cacheTable + " (key VARCHAR(255) PRIMARY KEY, value TEXT NOT NULL, expires_at BIGINT NOT NULL)":
		return fakeResult{}, nil
	case updateCache:
		key, err := namedString(args, 2)
		if err != nil {
			return nil, err
		}
		if _, ok := c.db.rows[key]; !ok {
			return fakeResult{}, nil
		}
		value, err := namedString(args, 0)
		if err != nil {
			return nil, err
		}
		expiresAt, err := namedInt(args, 1)
		if err != nil {
			return nil, err
		}
		c.db.rows[key] = fakeRow{value: value, expiresAt: expiresAt}
		return fakeResult{affected: 1}, nil
	case insertCache:
		key, err := namedString(args, 0)
		if err != nil {
			return nil, err
		}
		if _, ok := c.db.rows[key]; ok {
			return nil, errors.New("fake: duplicate key")
		}
		value, err := namedString(args, 1)
		if err != nil {
			return nil, err
		}
		expiresAt, err := namedInt(args, 2)
		if err != nil {
			return nil, err
		}
		c.db.rows[key] = fakeRow{value: value, expiresAt: expiresAt}
		return fakeResult{affected: 1}, nil
	case deleteCache:
		key, err := namedString(args, 0)
		if err != nil {
			return nil, err
		}
		_, ok := c.db.rows[key]
		delete(c.db.rows, key)
		if ok {
			return fakeResult{affected: 1}, nil
		}
		return fakeResult{}, nil
	case clearCache:
		c.db.rows = make(map[string]fakeRow)
		return fakeResult{}, nil
	case purgeCache:
		now := args[0].Value.(int64)
		removed := int64(0)
		for key, row := range c.db.rows {
			if row.expiresAt > 0 && row.expiresAt <= now {
				delete(c.db.rows, key)
				removed++
			}
		}
		return fakeResult{affected: removed}, nil
	case deleteCachePrefix:
		pattern, err := namedString(args, 0)
		if err != nil {
			return nil, err
		}
		prefix := strings.TrimSuffix(pattern, "%")
		prefix = strings.ReplaceAll(prefix, "!!", "\x00")
		prefix = strings.ReplaceAll(prefix, "!%", "%")
		prefix = strings.ReplaceAll(prefix, "!_", "_")
		prefix = strings.ReplaceAll(prefix, "\x00", "!")
		removed := int64(0)
		for key := range c.db.rows {
			if strings.HasPrefix(key, prefix) {
				delete(c.db.rows, key)
				removed++
			}
		}
		return fakeResult{affected: removed}, nil
	default:
		return nil, fmt.Errorf("fake: unexpected exec %q", query)
	}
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
