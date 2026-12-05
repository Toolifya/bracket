package session

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// Data is the JSON-compatible payload of a session.
type Data map[string]any

// Store persists session data. Load returns false when id is absent or
// expired. Save replaces the complete payload; stores may clone it.
type Store interface {
	Load(ctx context.Context, id string) (Data, bool, error)
	Save(ctx context.Context, id string, data Data, expiresAt time.Time) error
	Delete(ctx context.Context, id string) error
}

type memoryEntry struct {
	data      Data
	expiresAt time.Time
}

// MemoryStore is a concurrency-safe in-memory Store. Veriler JSON üzerinden
// kopyalanır; böylece çağıranlar store içindeki map'i paylaşmaz.
type MemoryStore struct {
	mu      sync.Mutex
	entries map[string]memoryEntry
	now     func() time.Time
	saves   uint64
}

const memoryPurgeInterval = 256

// NewMemoryStore creates an empty in-memory store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		entries: make(map[string]memoryEntry),
		now:     time.Now,
	}
}

// Load returns a copy of an unexpired session.
func (s *MemoryStore) Load(ctx context.Context, id string) (Data, bool, error) {
	if s == nil {
		return nil, false, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return nil, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, ok := s.entries[id]
	if !ok {
		return nil, false, nil
	}
	if !entry.expiresAt.After(s.clock()) {
		delete(s.entries, id)
		return nil, false, nil
	}
	data, err := cloneData(entry.data)
	if err != nil {
		return nil, false, fmt.Errorf("session: load: %w", err)
	}
	return data, true, nil
}

// Save clones and stores data until expiresAt.
func (s *MemoryStore) Save(ctx context.Context, id string, data Data, expiresAt time.Time) error {
	if s == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	clone, err := cloneData(data)
	if err != nil {
		return fmt.Errorf("session: save: %w", err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.entries == nil {
		s.entries = make(map[string]memoryEntry)
	}
	s.entries[id] = memoryEntry{data: clone, expiresAt: expiresAt}
	s.saves++
	if s.saves%memoryPurgeInterval == 0 {
		s.purgeLocked()
	}
	return nil
}

// Purge removes expired sessions and returns the number deleted. MemoryStore
// also runs this opportunistically every 256 saves so abandoned sessions do
// not grow without bound.
func (s *MemoryStore) Purge(ctx context.Context) (int, error) {
	if s == nil {
		return 0, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.purgeLocked(), nil
}

func (s *MemoryStore) purgeLocked() int {
	now := s.clock()
	removed := 0
	for id, entry := range s.entries {
		if !entry.expiresAt.After(now) {
			delete(s.entries, id)
			removed++
		}
	}
	return removed
}

// Delete removes id when present.
func (s *MemoryStore) Delete(ctx context.Context, id string) error {
	if s == nil {
		return ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.entries, id)
	return nil
}

func (s *MemoryStore) clock() time.Time {
	if s.now == nil {
		return time.Now()
	}
	return s.now()
}

func contextError(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	return ctx.Err()
}

func encodeData(data Data) ([]byte, error) {
	return json.Marshal(data)
}

func cloneData(data Data) (Data, error) {
	if data == nil {
		return nil, nil
	}
	payload, err := encodeData(data)
	if err != nil {
		return nil, err
	}
	var clone Data
	if err := json.Unmarshal(payload, &clone); err != nil {
		return nil, err
	}
	return clone, nil
}
