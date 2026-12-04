package middleware

import (
	"context"
	"sync"
	"time"
)

type rateLimitEntry struct {
	count int
	reset time.Time
}

// MemoryRateLimitStore is a concurrency-safe, process-local RateLimitStore.
// It is suitable for a single instance; use SQLRateLimitStore when several
// processes must share one limit.
type MemoryRateLimitStore struct {
	mu          sync.Mutex
	entries     map[string]rateLimitEntry
	maxEntries  int
	lastCleanup time.Time
}

// NewMemoryRateLimitStore creates a store bounded to maxEntries keys. A
// non-positive value uses the default of 10000.
func NewMemoryRateLimitStore(maxEntries int) *MemoryRateLimitStore {
	if maxEntries <= 0 {
		maxEntries = defaultRateLimitEntries
	}
	return &MemoryRateLimitStore{
		entries:    make(map[string]rateLimitEntry),
		maxEntries: maxEntries,
	}
}

// Increment records one hit for key in the current fixed window.
func (s *MemoryRateLimitStore) Increment(ctx context.Context, key string, now time.Time, window time.Duration) (int, time.Time, error) {
	if s == nil {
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

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[key]
	if !ok && len(s.entries) >= s.maxEntries {
		if s.lastCleanup.IsZero() || !now.Before(s.lastCleanup.Add(window)) {
			s.cleanupLocked(now)
			s.lastCleanup = now
		}
		if len(s.entries) >= s.maxEntries {
			return 0, time.Time{}, ErrRateLimitStoreFull
		}
	}
	if entry.reset.IsZero() || !now.Before(entry.reset) {
		entry.count = 0
		entry.reset = now.Add(window)
	}
	entry.count++
	s.entries[key] = entry
	return entry.count, entry.reset, nil
}

func (s *MemoryRateLimitStore) cleanupLocked(now time.Time) {
	for key, entry := range s.entries {
		if !now.Before(entry.reset) {
			delete(s.entries, key)
		}
	}
}
