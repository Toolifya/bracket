package cache

import (
	"context"
	"strings"
)

// PrefixStore is implemented by stores that can delete keys by prefix.
type PrefixStore interface {
	DeletePrefix(ctx context.Context, prefix string) (int, error)
}

// DeletePrefix removes every key that starts with prefix when the store
// supports it and returns the number of removed keys. Stores opt in by
// implementing PrefixStore.
func DeletePrefix(ctx context.Context, store Store, prefix string) (int, error) {
	if store == nil {
		return 0, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	if prefix == "" {
		return 0, ErrEmptyKey
	}
	deleter, ok := store.(PrefixStore)
	if !ok {
		return 0, ErrUnsupported
	}
	return deleter.DeletePrefix(ctx, prefix)
}

// DeletePrefix removes every key starting with prefix.
func (s *MemoryStore) DeletePrefix(ctx context.Context, prefix string) (int, error) {
	if s == nil {
		return 0, ErrNilStore
	}
	if err := contextError(ctx); err != nil {
		return 0, err
	}
	if prefix == "" {
		return 0, ErrEmptyKey
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	removed := 0
	for key := range s.entries {
		if strings.HasPrefix(key, prefix) {
			delete(s.entries, key)
			removed++
		}
	}
	return removed, nil
}

// escapeLikePrefix escapes LIKE wildcards so prefix is matched literally.
func escapeLikePrefix(prefix string) string {
	prefix = strings.ReplaceAll(prefix, "!", "!!")
	prefix = strings.ReplaceAll(prefix, "%", "!%")
	return strings.ReplaceAll(prefix, "_", "!_")
}

var _ PrefixStore = (*MemoryStore)(nil)
var _ PrefixStore = (*SQLStore)(nil)
