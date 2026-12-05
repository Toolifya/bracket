package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/Toolifya/bracket/database"
)

const (
	createRateLimits = "CREATE TABLE IF NOT EXISTS rate_limits (bucket VARCHAR(255) PRIMARY KEY, hits BIGINT NOT NULL, reset_at BIGINT NOT NULL)"
	updateRateLimits = "UPDATE rate_limits SET hits = CASE WHEN reset_at <= ? THEN 1 ELSE hits + 1 END, reset_at = CASE WHEN reset_at <= ? THEN ? ELSE reset_at END WHERE bucket = ?"
	insertRateLimits = "INSERT INTO rate_limits (bucket, hits, reset_at) VALUES (?, 1, ?)"
	selectRateLimits = "SELECT hits, reset_at FROM rate_limits WHERE bucket = ?"
	purgeRateLimits  = "DELETE FROM rate_limits WHERE reset_at <= ?"
	resetRateLimits  = "DELETE FROM rate_limits WHERE bucket = ?"
)

// SQLRateLimitStore shares fixed-window counters through a database table. It
// uses the fixed rate_limits table and is safe for multiple processes.
type SQLRateLimitStore struct {
	db database.Executor
}

// NewSQLRateLimitStore creates a store around db. A nil database panics.
func NewSQLRateLimitStore(db *database.DB) *SQLRateLimitStore {
	if db == nil {
		panic("middleware: nil database")
	}
	return &SQLRateLimitStore{db: db}
}

// NewSQLRateLimitStoreWith creates a store around any executor, including a
// transaction obtained from database.DB.Transaction. A nil executor panics.
func NewSQLRateLimitStoreWith(exec database.Executor) *SQLRateLimitStore {
	if exec == nil {
		panic("middleware: nil database")
	}
	return &SQLRateLimitStore{db: exec}
}

// Ensure creates the rate_limits table when it does not exist.
func (s *SQLRateLimitStore) Ensure(ctx context.Context) error {
	if s == nil || s.db == nil {
		return ErrNilRateLimitStore
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if _, err := s.db.Exec(ctx, createRateLimits); err != nil {
		return fmt.Errorf("middleware: ensure rate limits: %w", err)
	}
	return nil
}

// Increment records one hit for key. The conditional UPDATE is atomic per row
// so concurrent processes see a consistent count; a concurrent insert is
// retried once.
func (s *SQLRateLimitStore) Increment(ctx context.Context, key string, now time.Time, window time.Duration) (int, time.Time, error) {
	if s == nil || s.db == nil {
		return 0, time.Time{}, ErrNilRateLimitStore
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return 0, time.Time{}, err
	}
	if window <= 0 {
		return 0, time.Time{}, ErrInvalidRateLimit
	}

	nowUnix := now.Unix()
	resetUnix := now.Add(window).Unix()

	result, err := s.db.Exec(ctx, updateRateLimits, nowUnix, nowUnix, resetUnix, key)
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("middleware: rate limit update: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, time.Time{}, fmt.Errorf("middleware: rate limit update: %w", err)
	}
	if affected == 0 {
		if _, err := s.db.Exec(ctx, insertRateLimits, key, resetUnix); err != nil {
			// A concurrent process may have inserted the row between our update
			// and insert. Re-run the update; if it still matches nothing the
			// insert error is real.
			retry, retryErr := s.db.Exec(ctx, updateRateLimits, nowUnix, nowUnix, resetUnix, key)
			retryAffected, retryAffectedErr := int64(0), error(nil)
			if retryErr == nil {
				retryAffected, retryAffectedErr = retry.RowsAffected()
			}
			if retryErr != nil || retryAffectedErr != nil || retryAffected == 0 {
				return 0, time.Time{}, fmt.Errorf("middleware: rate limit insert: %w", err)
			}
		}
	}

	var hits int64
	var resetAt int64
	if err := s.db.QueryRow(ctx, selectRateLimits, key).Scan(&hits, &resetAt); err != nil {
		return 0, time.Time{}, fmt.Errorf("middleware: rate limit read: %w", err)
	}
	return int(hits), time.Unix(resetAt, 0), nil
}

// Purge removes expired rate-limit windows and returns the number deleted.
func (s *SQLRateLimitStore) Purge(ctx context.Context, now time.Time) (int, error) {
	if s == nil || s.db == nil {
		return 0, ErrNilRateLimitStore
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	result, err := s.db.Exec(ctx, purgeRateLimits, now.Unix())
	if err != nil {
		return 0, fmt.Errorf("middleware: rate limit purge: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("middleware: rate limit purge: %w", err)
	}
	return int(affected), nil
}

// Reset removes one rate-limit window so the next request starts fresh.
func (s *SQLRateLimitStore) Reset(ctx context.Context, key string) error {
	if s == nil || s.db == nil {
		return ErrNilRateLimitStore
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, resetRateLimits, key); err != nil {
		return fmt.Errorf("middleware: rate limit reset: %w", err)
	}
	return nil
}

var (
	_ RateLimitStore = (*MemoryRateLimitStore)(nil)
	_ RateLimitStore = (*SQLRateLimitStore)(nil)
)
