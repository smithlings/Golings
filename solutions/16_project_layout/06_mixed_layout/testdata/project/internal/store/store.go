// Package store keeps the short links in memory.
package store

import (
	"fmt"
	"net/url"
	"sync"

	"github.com/acme/shorty/internal/code"
)

// Store maps short codes to URLs. It is safe for concurrent use.
type Store struct {
	mu    sync.Mutex
	next  int
	links map[string]string
}

// New returns an empty store. Codes start at 1000 so they are never
// shorter than two characters.
func New() *Store {
	return &Store{next: 1000, links: make(map[string]string)}
}

// Add stores rawURL and returns its short code.
func (s *Store) Add(rawURL string) (string, error) {
	if !validURL(rawURL) {
		return "", fmt.Errorf("%q is not an http(s) URL", rawURL)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := code.Encode(s.next)
	s.next++
	s.links[c] = rawURL
	return c, nil
}

// Lookup returns the URL stored under c.
func (s *Store) Lookup(c string) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.links[c]
	return u, ok
}

func validURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	return err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
