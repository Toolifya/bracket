package middleware

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Toolifya/bracket/database"
)

type rlRow struct {
	hits  int64
	reset int64
}

type rlState struct {
	mu   sync.Mutex
	rows map[string]rlRow
}

func newRLState() *rlState {
	return &rlState{rows: make(map[string]rlRow)}
}

type rlConnector struct{ state *rlState }

func (c *rlConnector) Connect(context.Context) (driver.Conn, error) {
	return &rlConn{state: c.state}, nil
}

func (c *rlConnector) Driver() driver.Driver { return rlDriver{} }

type rlDriver struct{}

func (rlDriver) Open(string) (driver.Conn, error) {
	return &rlConn{state: newRLState()}, nil
}

type rlConn struct{ state *rlState }

func (c *rlConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare is not supported")
}

func (c *rlConn) Close() error { return nil }

func (c *rlConn) Begin() (driver.Tx, error) {
	return nil, errors.New("transactions are not supported")
}

func (c *rlConn) ExecContext(_ context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	switch {
	case strings.Contains(query, "CREATE TABLE"):
		return rlResult(0), nil
	case strings.Contains(query, "UPDATE rate_limits"):
		if len(args) != 4 {
			return nil, errors.New("unexpected update args")
		}
		bucket := args[3].Value.(string)
		now := args[0].Value.(int64)
		reset := args[2].Value.(int64)
		row, ok := c.state.rows[bucket]
		if !ok {
			return rlResult(0), nil
		}
		if row.reset <= now {
			row.hits = 1
			row.reset = reset
		} else {
			row.hits++
		}
		c.state.rows[bucket] = row
		return rlResult(1), nil
	case strings.Contains(query, "INSERT INTO rate_limits"):
		if len(args) != 2 {
			return nil, errors.New("unexpected insert args")
		}
		bucket := args[0].Value.(string)
		reset := args[1].Value.(int64)
		if _, ok := c.state.rows[bucket]; ok {
			return nil, errors.New("UNIQUE constraint failed: rate_limits.bucket")
		}
		c.state.rows[bucket] = rlRow{hits: 1, reset: reset}
		return rlResult(1), nil
	case strings.Contains(query, "DELETE FROM rate_limits WHERE reset_at"):
		if len(args) != 1 {
			return nil, errors.New("unexpected purge args")
		}
		now := args[0].Value.(int64)
		removed := int64(0)
		for bucket, row := range c.state.rows {
			if row.reset <= now {
				delete(c.state.rows, bucket)
				removed++
			}
		}
		return rlResult(removed), nil
	case strings.Contains(query, "DELETE FROM rate_limits WHERE bucket"):
		if len(args) != 1 {
			return nil, errors.New("unexpected reset args")
		}
		bucket := args[0].Value.(string)
		_, ok := c.state.rows[bucket]
		delete(c.state.rows, bucket)
		if ok {
			return rlResult(1), nil
		}
		return rlResult(0), nil
	default:
		return nil, errors.New("unexpected exec: " + query)
	}
}

func (c *rlConn) QueryContext(_ context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	c.state.mu.Lock()
	defer c.state.mu.Unlock()

	if !strings.Contains(query, "SELECT hits, reset_at") {
		return nil, errors.New("unexpected query: " + query)
	}
	if len(args) != 1 {
		return nil, errors.New("unexpected select args")
	}
	bucket := args[0].Value.(string)
	row, ok := c.state.rows[bucket]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return &rlRows{hits: row.hits, reset: row.reset}, nil
}

type rlResult int64

func (r rlResult) LastInsertId() (int64, error) { return 0, nil }
func (r rlResult) RowsAffected() (int64, error) { return int64(r), nil }

type rlRows struct {
	hits  int64
	reset int64
	done  bool
}

func (r *rlRows) Columns() []string { return []string{"hits", "reset_at"} }
func (r *rlRows) Close() error      { return nil }

func (r *rlRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.hits
	dest[1] = r.reset
	return nil
}

func newRatelimitDB(state *rlState) *database.DB {
	return database.Wrap(sql.OpenDB(&rlConnector{state: state}), database.Question{})
}

func TestSQLRateLimitStore(t *testing.T) {
	store := NewSQLRateLimitStore(newRatelimitDB(newRLState()))
	ctx := context.Background()
	if err := store.Ensure(ctx); err != nil {
		t.Fatalf("Ensure: %v", err)
	}

	now := time.Unix(1_700_000_000, 0)
	count, reset, err := store.Increment(ctx, "client", now, time.Minute)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if count != 1 || !reset.Equal(now.Add(time.Minute)) {
		t.Fatalf("first = %d, %v", count, reset)
	}

	count, reset, err = store.Increment(ctx, "client", now, time.Minute)
	if err != nil || count != 2 || !reset.Equal(now.Add(time.Minute)) {
		t.Fatalf("second = %d, %v, %v", count, reset, err)
	}

	count, reset, err = store.Increment(ctx, "client", now.Add(time.Minute), time.Minute)
	if err != nil || count != 1 || !reset.Equal(now.Add(2*time.Minute)) {
		t.Fatalf("after reset = %d, %v, %v", count, reset, err)
	}

	count, _, err = store.Increment(ctx, "other", now, time.Minute)
	if err != nil || count != 1 {
		t.Fatalf("independent key = %d, %v", count, err)
	}
}

func TestSQLRateLimitStoreValidation(t *testing.T) {
	store := NewSQLRateLimitStore(newRatelimitDB(newRLState()))
	if _, _, err := store.Increment(context.Background(), "k", time.Now(), 0); !errors.Is(err, ErrInvalidRateLimit) {
		t.Fatalf("zero window = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := store.Increment(ctx, "k", time.Now(), time.Minute); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled ctx = %v", err)
	}

	var nilStore *SQLRateLimitStore
	if _, _, err := nilStore.Increment(context.Background(), "k", time.Now(), time.Minute); !errors.Is(err, ErrNilRateLimitStore) {
		t.Fatalf("nil store = %v", err)
	}
}

func TestRateLimiterWithSQLStore(t *testing.T) {
	store := NewSQLRateLimitStore(newRatelimitDB(newRLState()))
	limiter, err := NewRateLimiterWithStore(RateLimitConfig{Limit: 2, Window: time.Minute}, store)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Unix(1_700_000_000, 0)
	limiter.now = func() time.Time { return now }

	for attempt, want := range []bool{true, true, false, false} {
		allowed, remaining, _ := limiter.Allow("client")
		if allowed != want {
			t.Fatalf("attempt %d = %v, want %v", attempt, allowed, want)
		}
		if allowed && remaining != 0 && attempt == 1 {
			t.Fatalf("remaining after second = %d", remaining)
		}
	}

	now = now.Add(time.Minute)
	if allowed, remaining, _ := limiter.Allow("client"); !allowed || remaining != 1 {
		t.Fatalf("after reset = %v, %d", allowed, remaining)
	}
}
