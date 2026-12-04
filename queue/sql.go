package queue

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
	createQueue  = "CREATE TABLE IF NOT EXISTS queue_jobs (id VARCHAR(255) PRIMARY KEY, name VARCHAR(255) NOT NULL, payload TEXT NOT NULL, attempts INTEGER NOT NULL, available_at BIGINT NOT NULL, created_at BIGINT NOT NULL, reserved INTEGER NOT NULL)"
	insertQueue  = "INSERT INTO queue_jobs (id, name, payload, attempts, available_at, created_at, reserved) VALUES (?, ?, ?, ?, ?, ?, 0)"
	selectQueue  = "SELECT id, name, payload, attempts, available_at, created_at FROM queue_jobs WHERE reserved = 0 AND available_at <= ? ORDER BY created_at ASC, id ASC LIMIT 1"
	claimQueue   = "UPDATE queue_jobs SET reserved = 1, attempts = attempts + 1 WHERE id = ? AND reserved = 0"
	deleteQueue  = "DELETE FROM queue_jobs WHERE id = ?"
	releaseQueue = "UPDATE queue_jobs SET reserved = 0, available_at = ? WHERE id = ? AND reserved = 1"
	sizeQueue    = "SELECT COUNT(*) FROM queue_jobs"
	clearQueue   = "DELETE FROM queue_jobs"
)

var errReserveRetry = errors.New("queue: reserve retry")

// SQL stores jobs in a fixed queue_jobs table. Yük TEXT sütununda base64
// olarak saklanır; böylece sürücüden bağımsız çalışır.
type SQL struct {
	db  *database.DB
	now func() time.Time
}

// NewSQL creates a queue around db. db nil ise panic eder.
func NewSQL(db *database.DB) *SQL {
	if db == nil {
		panic("queue: nil database")
	}
	return &SQL{db: db, now: time.Now}
}

// Ensure creates the queue table when it does not exist.
func (s *SQL) Ensure(ctx context.Context) error {
	if s == nil || s.db == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, createQueue); err != nil {
		return fmt.Errorf("queue: ensure table: %w", err)
	}
	return nil
}

// Push inserts a job and returns its generated id.
func (s *SQL) Push(ctx context.Context, name string, payload []byte, delay time.Duration) (string, error) {
	if s == nil || s.db == nil {
		return "", ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return "", err
	}
	if err := validateName(name); err != nil {
		return "", err
	}
	job, err := newJob(name, payload, delay, s.clock())
	if err != nil {
		return "", err
	}
	encoded := base64.StdEncoding.EncodeToString(job.Payload)
	if _, err := s.db.Exec(ctx, insertQueue, job.ID, job.Name, encoded, 0, job.AvailableAt.Unix(), job.CreatedAt.Unix()); err != nil {
		return "", fmt.Errorf("queue: push: %w", err)
	}
	return job.ID, nil
}

// Reserve atomically claims one available job.
func (s *SQL) Reserve(ctx context.Context) (*Job, error) {
	if s == nil || s.db == nil {
		return nil, ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return nil, err
	}
	for {
		job, err := s.reserveOnce(ctx)
		if errors.Is(err, errReserveRetry) {
			continue
		}
		return job, err
	}
}

func (s *SQL) reserveOnce(ctx context.Context) (*Job, error) {
	var reserved *Job
	err := s.db.Transaction(ctx, func(ctx context.Context, tx *database.Tx) error {
		now := s.clock().Unix()
		var (
			id          string
			name        string
			encoded     string
			attempts    int64
			availableAt int64
			createdAt   int64
		)
		err := tx.QueryRow(ctx, selectQueue, now).Scan(&id, &name, &encoded, &attempts, &availableAt, &createdAt)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrEmpty
			}
			return fmt.Errorf("queue: reserve: %w", err)
		}
		result, err := tx.Exec(ctx, claimQueue, id)
		if err != nil {
			return fmt.Errorf("queue: claim: %w", err)
		}
		affected, err := result.RowsAffected()
		if err != nil {
			return fmt.Errorf("queue: claim: %w", err)
		}
		if affected == 0 {
			return errReserveRetry
		}
		payload, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return fmt.Errorf("queue: decode payload: %w", err)
		}
		reserved = &Job{
			ID:          id,
			Name:        name,
			Payload:     payload,
			Attempts:    int(attempts) + 1,
			AvailableAt: time.Unix(availableAt, 0),
			CreatedAt:   time.Unix(createdAt, 0),
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return reserved, nil
}

// Delete removes a job.
func (s *SQL) Delete(ctx context.Context, id string) error {
	if s == nil || s.db == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}
	result, err := s.db.Exec(ctx, deleteQueue, id)
	if err != nil {
		return fmt.Errorf("queue: delete: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("queue: delete: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// Release makes a job available again after delay.
func (s *SQL) Release(ctx context.Context, id string, delay time.Duration) error {
	if s == nil || s.db == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if err := validateID(id); err != nil {
		return err
	}
	availableAt := s.clock().Add(nonNegative(delay)).Unix()
	result, err := s.db.Exec(ctx, releaseQueue, availableAt, id)
	if err != nil {
		return fmt.Errorf("queue: release: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("queue: release: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// Size returns the total number of queued jobs.
func (s *SQL) Size(ctx context.Context) (int, error) {
	if s == nil || s.db == nil {
		return 0, ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	var count int
	if err := s.db.QueryRow(ctx, sizeQueue).Scan(&count); err != nil {
		return 0, fmt.Errorf("queue: size: %w", err)
	}
	return count, nil
}

// Clear removes every queued job.
func (s *SQL) Clear(ctx context.Context) error {
	if s == nil || s.db == nil {
		return ErrNilQueue
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	if _, err := s.db.Exec(ctx, clearQueue); err != nil {
		return fmt.Errorf("queue: clear: %w", err)
	}
	return nil
}

func (s *SQL) clock() time.Time {
	if s == nil || s.now == nil {
		return time.Now()
	}
	return s.now()
}

var _ Queue = (*File)(nil)
var _ Queue = (*SQL)(nil)
