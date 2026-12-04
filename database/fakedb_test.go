package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const fakeDriverName = "bracket_test_driver"

func init() {
	sql.Register(fakeDriverName, fakeDriver{})
}

var (
	fakeStores sync.Map
	fakeDSNs   atomic.Uint64
)

// openFake opens a DB backed by a fresh in-memory fake store.
func openFake(t *testing.T, dialect Dialect) (*DB, *fakeStore) {
	t.Helper()

	store := newFakeStore()
	dsn := fmt.Sprintf("fake-%d", fakeDSNs.Add(1))
	fakeStores.Store(dsn, store)

	db, err := Open(fakeDriverName, dsn, dialect)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		_ = db.Close()
		fakeStores.Delete(dsn)
	})
	return db, store
}

type fakeDriver struct{}

func (fakeDriver) Open(name string) (driver.Conn, error) {
	value, ok := fakeStores.Load(name)
	if !ok {
		return nil, fmt.Errorf("fake: unknown dsn %q", name)
	}
	return &fakeConn{store: value.(*fakeStore)}, nil
}

type fakeConn struct {
	store *fakeStore
}

func (c *fakeConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("fake: Prepare is not supported")
}

func (c *fakeConn) Close() error { return nil }

func (c *fakeConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *fakeConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	return c.store.begin()
}

func (c *fakeConn) Ping(context.Context) error { return nil }

func (c *fakeConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	return c.store.exec(query, namedValues(args))
}

func (c *fakeConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	return c.store.query(query, namedValues(args))
}

type fakeTx struct {
	store *fakeStore
	mu    sync.Mutex
	ops   []fakeOp
	done  bool
}

type fakeOp struct {
	query string
	args  []driver.Value
}

func (t *fakeTx) Commit() error {
	t.store.mu.Lock()
	if t.store.active != t {
		t.store.mu.Unlock()
		return errors.New("fake: transaction is not active")
	}
	ops := append([]fakeOp(nil), t.ops...)
	t.store.active = nil
	t.store.mu.Unlock()

	for _, op := range ops {
		if _, err := t.store.exec(op.query, op.args); err != nil {
			return err
		}
	}
	return nil
}

func (t *fakeTx) Rollback() error {
	t.store.mu.Lock()
	defer t.store.mu.Unlock()
	if t.store.active != t {
		return errors.New("fake: transaction is not active")
	}
	t.store.active = nil
	t.ops = nil
	return nil
}

type fakeResult struct {
	lastID   int64
	affected int64
}

func (r fakeResult) LastInsertId() (int64, error) { return r.lastID, nil }
func (r fakeResult) RowsAffected() (int64, error) { return r.affected, nil }

type fakeStore struct {
	mu         sync.Mutex
	active     *fakeTx
	applied    []string
	statements []string
	args       [][]driver.Value
	tables     map[string]fakeTable
}

type fakeTable struct {
	columns []string
	rows    [][]driver.Value
}

func newFakeStore() *fakeStore {
	return &fakeStore{tables: make(map[string]fakeTable)}
}

func (s *fakeStore) begin() (driver.Tx, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active != nil {
		return nil, errors.New("fake: nested transaction")
	}
	tx := &fakeTx{store: s}
	s.active = tx
	return tx, nil
}

// seed registers the rows returned for an exact query.
func (s *fakeStore) seed(query string, columns []string, rows ...[]driver.Value) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tables[query] = fakeTable{columns: columns, rows: rows}
}

func (s *fakeStore) appliedNames() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.applied...)
}

func (s *fakeStore) recordedStatements() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.statements...)
}

func (s *fakeStore) recordedArgs() [][]driver.Value {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([][]driver.Value, len(s.args))
	for index, args := range s.args {
		out[index] = append([]driver.Value(nil), args...)
	}
	return out
}

func (s *fakeStore) exec(query string, args []driver.Value) (driver.Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.active != nil {
		s.active.ops = append(s.active.ops, fakeOp{
			query: query,
			args:  append([]driver.Value(nil), args...),
		})
		return fakeResult{affected: 1}, nil
	}
	return s.record(query, args)
}

func (s *fakeStore) record(query string, args []driver.Value) (driver.Result, error) {

	s.statements = append(s.statements, query)
	s.args = append(s.args, append([]driver.Value(nil), args...))

	if strings.Contains(query, "(version, applied_at)") && len(args) > 0 {
		version := fmt.Sprint(args[0])
		for _, applied := range s.applied {
			if applied == version {
				return fakeResult{affected: 1}, nil
			}
		}
		s.applied = append(s.applied, version)
	}
	return fakeResult{lastID: 1, affected: 1}, nil
}

func (s *fakeStore) query(query string, args []driver.Value) (driver.Rows, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.statements = append(s.statements, query)
	s.args = append(s.args, append([]driver.Value(nil), args...))

	if strings.HasPrefix(query, "SELECT version FROM ") {
		versions := append([]string(nil), s.applied...)
		sort.Strings(versions)
		rows := make([][]driver.Value, len(versions))
		for index, version := range versions {
			rows[index] = []driver.Value{version}
		}
		return &fakeRows{columns: []string{"version"}, rows: rows}, nil
	}
	if table, ok := s.tables[query]; ok {
		return &fakeRows{columns: table.columns, rows: table.rows}, nil
	}
	return &fakeRows{columns: []string{"id"}}, nil
}

type fakeRows struct {
	columns []string
	rows    [][]driver.Value
	index   int
}

func (r *fakeRows) Columns() []string { return r.columns }
func (r *fakeRows) Close() error      { return nil }

func (r *fakeRows) Next(dest []driver.Value) error {
	if r.index >= len(r.rows) {
		return io.EOF
	}
	row := r.rows[r.index]
	r.index++
	for index := range dest {
		if index < len(row) {
			dest[index] = row[index]
		}
	}
	return nil
}

func namedValues(args []driver.NamedValue) []driver.Value {
	values := make([]driver.Value, len(args))
	for index, arg := range args {
		values[index] = arg.Value
	}
	return values
}

var (
	_ driver.Driver         = fakeDriver{}
	_ driver.Conn           = (*fakeConn)(nil)
	_ driver.ConnBeginTx    = (*fakeConn)(nil)
	_ driver.ExecerContext  = (*fakeConn)(nil)
	_ driver.QueryerContext = (*fakeConn)(nil)
	_ driver.Pinger         = (*fakeConn)(nil)
	_ driver.Tx             = (*fakeTx)(nil)
)
