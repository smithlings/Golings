//go:build racebug

package racewitness

import (
	"sync"
	"time"
)

// Store keeps the last time each session was seen.
type Store struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

// NewStore returns an empty Store.
func NewStore() *Store {
	return &Store{seen: make(map[string]time.Time)}
}

// Touch records that session id was seen at now. This is the old code: it
// writes the map without holding the lock.
func (s *Store) Touch(id string, now time.Time) {
	s.seen[id] = now
}

// Get returns when session id was last seen.
func (s *Store) Get(id string) (time.Time, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.seen[id]
	return t, ok
}
