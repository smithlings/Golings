// Package corpus is sample code for the doc checker. It is never built.
package corpus

import "sync"

// Store holds sessions in memory.
type Store struct {
	mu   sync.Mutex
	data map[string]string
}

// NewStore returns an empty Store.
func NewStore() *Store { return &Store{data: map[string]string{}} }

func (s *Store) Get(key string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.data[key]
}

// Put stores value under key.
func (s *Store) Put(key, value string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = value
}

func (s Store) Len() int { return len(s.data) }

func (s *Store) lock() { s.mu.Lock() }

type index struct{ keys []string }

func (i *index) Add(key string) { i.keys = append(i.keys, key) }

func (i *index) Keys() []string { return i.keys }
