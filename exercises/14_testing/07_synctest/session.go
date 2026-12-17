// I AM NOT DONE

// Code that waits (timeouts, expiry, retries with backoff) makes slow tests
// if the test waits for real. testing/synctest (Go 1.25) runs a test in a
// bubble with a fake clock. Inside it, time.Sleep, timers and time.Now
// advance instantly whenever every goroutine in the bubble is blocked, so
// a test of a one-hour timeout takes microseconds:
//
//	func TestRetryBackoff(t *testing.T) {
//		synctest.Test(t, func(t *testing.T) {
//			start := time.Now()
//			Retry(flakyCall)               // sleeps 1s, 2s, 4s between tries
//			if time.Since(start) != 7*time.Second { ... }
//		})
//	}
//
// Use the t passed into the function, not the outer one.
//
// check_test.go runs TestExpiry with a 1 second timeout.
//
// TestExpiry sleeps for real and takes 3 seconds.
//
// Ask yourself: Which timer here would take real seconds without the fake
// clock?
//
// Done when: TestExpiry in session_test.go passes in under a second, still
// checking that a session from NewStore is valid at 1.5s and expired at 3s.
package session

import (
	"sync"
	"time"
)

// Store keeps login sessions that expire ttl after they were created.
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
	return ok && time.Since(created) < s.ttl
}
