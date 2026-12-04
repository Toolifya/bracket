package queue

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"
)

// MaxNameLength bounds job names.
const MaxNameLength = 255

// Job is one queued payload.
type Job struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Payload     []byte    `json:"payload"`
	Attempts    int       `json:"attempts"`
	AvailableAt time.Time `json:"available_at"`
	CreatedAt   time.Time `json:"created_at"`
}

// Queue is the storage contract shared by the file and SQL drivers.
type Queue interface {
	Push(ctx context.Context, name string, payload []byte, delay time.Duration) (string, error)
	Reserve(ctx context.Context) (*Job, error)
	Delete(ctx context.Context, id string) error
	Release(ctx context.Context, id string, delay time.Duration) error
	Size(ctx context.Context) (int, error)
	Clear(ctx context.Context) error
}

func newJob(name string, payload []byte, delay time.Duration, now time.Time) (*Job, error) {
	id, err := newID()
	if err != nil {
		return nil, err
	}
	job := &Job{
		ID:          id,
		Name:        name,
		Payload:     append([]byte(nil), payload...),
		AvailableAt: now.Add(nonNegative(delay)),
		CreatedAt:   now,
	}
	return job, nil
}

func newID() (string, error) {
	var buffer [16]byte
	if _, err := rand.Read(buffer[:]); err != nil {
		return "", fmt.Errorf("queue: generate id: %w", err)
	}
	return hex.EncodeToString(buffer[:]), nil
}

func nonNegative(duration time.Duration) time.Duration {
	if duration < 0 {
		return 0
	}
	return duration
}

func validateName(name string) error {
	if name == "" {
		return ErrEmptyName
	}
	if len(name) > MaxNameLength {
		return fmt.Errorf("%w: %q exceeds %d bytes", ErrInvalidName, name, MaxNameLength)
	}
	for index := 0; index < len(name); index++ {
		character := name[index]
		switch {
		case character >= 'a' && character <= 'z':
		case character >= 'A' && character <= 'Z':
		case character >= '0' && character <= '9':
		case character == '_', character == '-', character == '.', character == ':':
		default:
			return fmt.Errorf("%w: %q may only contain letters, digits, '_', '-', '.' and ':'", ErrInvalidName, name)
		}
	}
	return nil
}

func validateID(id string) error {
	if len(id) != 32 {
		return fmt.Errorf("%w: %q", ErrInvalidJobID, id)
	}
	for index := 0; index < len(id); index++ {
		character := id[index]
		switch {
		case character >= '0' && character <= '9':
		case character >= 'a' && character <= 'f':
		default:
			return fmt.Errorf("%w: %q", ErrInvalidJobID, id)
		}
	}
	return nil
}

func contextError(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return ctx.Err()
}
