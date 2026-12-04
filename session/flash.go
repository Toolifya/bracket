package session

// Reserved keys used to carry flash messages between requests.
const (
	flashKey    = "_flash"
	flashNewKey = "_flash_new"
)

// Flash stores value for the next request. Repeating the same key keeps the
// last value. Values must be JSON compatible because the session store
// serializes them.
func (s *Session) Flash(key string, value any) {
	if s == nil || key == "" {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return
	}
	if s.values == nil {
		s.values = make(Data)
	}
	pending := s.flashBucketLocked(flashNewKey)
	if pending == nil {
		pending = make(map[string]any)
	}
	pending[key] = value
	s.values[flashNewKey] = pending
	s.dirty = true
}

// GetFlash returns and removes a value delivered by the previous request.
func (s *Session) GetFlash(key string) (any, bool) {
	if s == nil || key == "" {
		return nil, false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return nil, false
	}
	bucket := s.flashBucketLocked(flashKey)
	if bucket == nil {
		return nil, false
	}
	value, ok := bucket[key]
	if !ok {
		return nil, false
	}
	delete(bucket, key)
	if len(bucket) == 0 {
		delete(s.values, flashKey)
	} else {
		s.values[flashKey] = bucket
	}
	s.dirty = true
	return value, true
}

// Flashes returns a copy of the pending flash values and clears them.
func (s *Session) Flashes() map[string]any {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return nil
	}
	bucket := s.flashBucketLocked(flashKey)
	if len(bucket) == 0 {
		return nil
	}
	clone := make(map[string]any, len(bucket))
	for key, value := range bucket {
		clone[key] = value
	}
	delete(s.values, flashKey)
	s.dirty = true
	return clone
}

// rotateFlash promotes values flashed during this request and drops any
// leftover values from the previous request. Middleware calls it after the
// handler.
func (s *Session) rotateFlash() {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.destroyed {
		return
	}
	pending := s.flashBucketLocked(flashNewKey)
	delete(s.values, flashNewKey)
	if len(pending) == 0 {
		if _, exists := s.values[flashKey]; exists {
			delete(s.values, flashKey)
			s.dirty = true
		}
		return
	}
	s.values[flashKey] = pending
	s.dirty = true
}

func (s *Session) flashBucketLocked(key string) map[string]any {
	if s.values == nil {
		return nil
	}
	bucket, _ := s.values[key].(map[string]any)
	return bucket
}
