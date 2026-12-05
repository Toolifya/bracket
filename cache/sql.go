package cache

import (
	"context"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/Toolifya/bracket/database"
)

const (
	cacheTable        = "cache"
	getCache          = "SELECT value, expires_at FROM cache WHERE key = ?"
	updateCache       = "UPDATE cache SET value = ?, expires_at = ? WHERE key = ?"
	insertCache       = "INSERT INTO cache (key, value, expires_at) VALUES (?, ?, ?)"
	deleteCache       = "DELETE FROM cache WHERE key = ?"
	clearCache        = "DELETE FROM cache"
	deleteCachePrefix = "DELETE FROM cache WHERE key LIKE ? ESCAPE '!'"
	purgeCache        = "DELETE FROM cache WHERE expires_at > 0 AND expires_at <= ?"
	countCache        = "SELECT COUNT(*) FROM cache"
)

// SQLStore persists cached bytes in a fixed cache table. Değerler TEXT
// sütununda base64 olarak saklanır; böylece sürücüden bağımsız çalışır.
type SQLStore struct {
	db  database.Executor
	now func() time.Time
}

// NewSQLStore creates a store around db. db nil ise panic eder.
func NewSQLStore(db *database.DB) *SQLStore {
	if db == nil {
		panic("cache: nil database")
	}
	return &SQLStore{db: db, now: time.Now}
}

// NewSQLStoreWith creates a store around any executor, including a transaction
// obtained from database.DB.Transaction. exec nil ise panic eder.
func NewSQLStoreWith(exec database.Executor) *SQLStore {
	if exec == nil {
		panic("cache: nil database")
	}
	return &SQLStore{db: exec, now: time.Now}
}

// Ensure creates the cache table when it does not exist.
func (s *SQLStore) Ensure(ctx context.Context) error {
	if s == nil || s.db == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx, "CREATE TABLE IF NOT EXISTS "+cacheTable+" (key VARCHAR(255) PRIMARY KEY, value TEXT NOT NULL, expires_at BIGINT NOT NULL)")
	if err != nil {
		return fmt.Errorf("cache: ensure table: %w", err)
	}
	return nil
}

// Get reads an unexpired value.
func (s *SQLStore) Get(ctx context.Context, key string) ([]byte, bool, error) {
	if s == nil || s.db == nil {
		return nil, false, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return nil, false, err
	}
	if err := validateKey(key); err != nil {
		return nil, false, err
	}

	var encoded string
	var expiresUnix int64
	if err := s.db.QueryRow(ctx, getCache, key).Scan(&encoded, &expiresUnix); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("cache: get: %w", err)
	}
	if expiresUnix > 0 && !time.Unix(expiresUnix, 0).After(s.clock()) {
		if _, err := s.db.Exec(ctx, deleteCache, key); err != nil {
			return nil, false, fmt.Errorf("cache: delete expired: %w", err)
		}
		return nil, false, nil
	}
	value, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, false, fmt.Errorf("cache: decode: %w", err)
	}
	return value, true, nil
}

// Set updates or inserts value with an optional TTL.
func (s *SQLStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if s == nil || s.db == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if err := validateKey(key); err != nil {
		return err
	}
	expiresUnix := int64(0)
	if expiresAt := expiry(s.clock(), ttl); !expiresAt.IsZero() {
		expiresUnix = expiresAt.Unix()
	}
	encoded := base64.StdEncoding.EncodeToString(value)

	result, err := s.db.Exec(ctx, updateCache, encoded, expiresUnix, key)
	if err != nil {
		return fmt.Errorf("cache: set: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("cache: set: %w", err)
	}
	if affected > 0 {
		return nil
	}
	if _, err := s.db.Exec(ctx, insertCache, key, encoded, expiresUnix); err != nil {
		return fmt.Errorf("cache: set: %w", err)
	}
	return nil
}

// Delete removes key and reports whether a row was deleted.
func (s *SQLStore) Delete(ctx context.Context, key string) (bool, error) {
	if s == nil || s.db == nil {
		return false, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return false, err
	}
	if err := validateKey(key); err != nil {
		return false, err
	}
	result, err := s.db.Exec(ctx, deleteCache, key)
	if err != nil {
		return false, fmt.Errorf("cache: delete: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("cache: delete: %w", err)
	}
	return affected > 0, nil
}

// Clear removes every cached value.
func (s *SQLStore) Clear(ctx context.Context) error {
	if s == nil || s.db == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, clearCache); err != nil {
		return fmt.Errorf("cache: clear: %w", err)
	}
	return nil
}

// DeletePrefix removes every key starting with prefix and returns the count.
func (s *SQLStore) DeletePrefix(ctx context.Context, prefix string) (int, error) {
	if s == nil || s.db == nil {
		return 0, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	if prefix == "" {
		return 0, ErrEmptyKey
	}
	result, err := s.db.Exec(ctx, deleteCachePrefix, escapeLikePrefix(prefix)+"%")
	if err != nil {
		return 0, fmt.Errorf("cache: delete prefix: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("cache: delete prefix: %w", err)
	}
	return int(affected), nil
}

// Purge removes expired values and returns the number deleted. Values without
// a TTL are kept.
func (s *SQLStore) Purge(ctx context.Context) (int, error) {
	if s == nil || s.db == nil {
		return 0, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	result, err := s.db.Exec(ctx, purgeCache, s.clock().Unix())
	if err != nil {
		return 0, fmt.Errorf("cache: purge: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("cache: purge: %w", err)
	}
	return int(affected), nil
}

// Len returns the number of cached rows, including expired rows that have not
// been purged yet.
func (s *SQLStore) Len(ctx context.Context) (int, error) {
	if s == nil || s.db == nil {
		return 0, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	var count int
	if err := s.db.QueryRow(ctx, countCache).Scan(&count); err != nil {
		return 0, fmt.Errorf("cache: len: %w", err)
	}
	return count, nil
}

func (s *SQLStore) clock() time.Time {
	if s.now == nil {
		return time.Now()
	}
	return s.now()
}
