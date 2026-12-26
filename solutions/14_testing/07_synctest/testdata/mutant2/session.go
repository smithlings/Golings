package session

// A broken Store for check_test.go: sessions expire after half their ttl.

import (
	"sync"
	"time"
)

type Store struct {
	mu      sync.Mutex
	ttl     time.Duration
	created map[string]time.Time
}

func NewStore(ttl time.Duration) *Store {
	return &Store{ttl: ttl, created: make(map[string]time.Time)}
}

func (s *Store) Add(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.created[id] = time.Now()
}

func (s *Store) Valid(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	created, ok := s.created[id]
	return ok && time.Since(created) < s.ttl/2
}
