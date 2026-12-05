package session

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/Toolifya/bracket/database"
)

const (
	sessionsTable = "sessions"
	loadSession   = "SELECT data, expires_at FROM sessions WHERE id = ?"
	updateSession = "UPDATE sessions SET data = ?, expires_at = ? WHERE id = ?"
	insertSession = "INSERT INTO sessions (id, data, expires_at) VALUES (?, ?, ?)"
	deleteSession = "DELETE FROM sessions WHERE id = ?"
	purgeSessions = "DELETE FROM sessions WHERE expires_at <= ?"
)

// SQLStore persists sessions in a table with (id, data, expires_at). Tablo adı
// sabittir; böylece store dinamik SQL kimliği kabul etmez. Ensure ile tablo
// bir kez oluşturulur.
type SQLStore struct {
	db  database.Executor
	now func() time.Time
}

// NewSQLStore creates a store around db. db nil ise panic eder.
func NewSQLStore(db *database.DB) *SQLStore {
	if db == nil {
		panic("session: nil database")
	}
	return &SQLStore{db: db, now: time.Now}
}

// NewSQLStoreWith creates a store around any executor, including a transaction
// obtained from database.DB.Transaction. exec nil ise panic eder.
func NewSQLStoreWith(exec database.Executor) *SQLStore {
	if exec == nil {
		panic("session: nil database")
	}
	return &SQLStore{db: exec, now: time.Now}
}

// Ensure creates the sessions table when it does not exist.
func (s *SQLStore) Ensure(ctx context.Context) error {
	if s == nil || s.db == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	_, err := s.db.Exec(ctx, "CREATE TABLE IF NOT EXISTS "+sessionsTable+" (id VARCHAR(64) PRIMARY KEY, data TEXT NOT NULL, expires_at BIGINT NOT NULL)")
	if err != nil {
		return fmt.Errorf("session: ensure table: %w", err)
	}
	return nil
}

// Load reads and decodes an unexpired session.
func (s *SQLStore) Load(ctx context.Context, id string) (Data, bool, error) {
	if s == nil || s.db == nil {
		return nil, false, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return nil, false, err
	}
	var (
		payload     string
		expiresUnix int64
	)
	if err := s.db.QueryRow(ctx, loadSession, id).Scan(&payload, &expiresUnix); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("session: load: %w", err)
	}
	expiresAt := time.Unix(expiresUnix, 0).UTC()
	if !expiresAt.After(s.clock()) {
		_, _ = s.db.Exec(ctx, deleteSession, id)
		return nil, false, nil
	}
	var data Data
	if err := json.Unmarshal([]byte(payload), &data); err != nil {
		return nil, false, fmt.Errorf("session: decode: %w", err)
	}
	if data == nil {
		data = make(Data)
	}
	return data, true, nil
}

// Save updates an existing row or inserts a new one.
func (s *SQLStore) Save(ctx context.Context, id string, data Data, expiresAt time.Time) error {
	if s == nil || s.db == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	payload, err := encodeData(data)
	if err != nil {
		return fmt.Errorf("session: encode: %w", err)
	}
	result, err := s.db.Exec(ctx, updateSession, string(payload), expiresAt.Unix(), id)
	if err != nil {
		return fmt.Errorf("session: save: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("session: save: %w", err)
	}
	if affected > 0 {
		return nil
	}
	if _, err := s.db.Exec(ctx, insertSession, id, string(payload), expiresAt.Unix()); err != nil {
		return fmt.Errorf("session: save: %w", err)
	}
	return nil
}

// Delete removes id when present.
func (s *SQLStore) Delete(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, deleteSession, id); err != nil {
		return fmt.Errorf("session: delete: %w", err)
	}
	return nil
}

// Purge removes expired sessions and returns the number deleted.
func (s *SQLStore) Purge(ctx context.Context) (int, error) {
	if s == nil || s.db == nil {
		return 0, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	result, err := s.db.Exec(ctx, purgeSessions, s.clock().Unix())
	if err != nil {
		return 0, fmt.Errorf("session: purge: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("session: purge: %w", err)
	}
	return int(affected), nil
}

func (s *SQLStore) clock() time.Time {
	if s.now == nil {
		return time.Now()
	}
	return s.now()
}
