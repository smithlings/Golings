// This is a small piece of HTTP middleware that counts how many times each
// path was requested, plus a handler that reports the counts as JSON. A
// real server runs every request in its own goroutine, so both are called
// concurrently. An idea from an earlier chapter is wrong in this code.
//
// Done when: Tracker from NewTracker has Middleware, which counts every
// request that passes through it by URL path, and Stats, which answers
// with a JSON object of path to count; both stay correct when many
// requests arrive at once.
package visitstats

import (
	"encoding/json"
	"net/http"
	"sync"
)

type Tracker struct {
	mu   sync.Mutex
	seen map[string]int
}

func NewTracker() *Tracker {
	return &Tracker{seen: make(map[string]int)}
}

// Middleware counts the request, then calls next.
func (t *Tracker) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.mu.Lock()
		t.seen[r.URL.Path]++
		t.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

// Stats writes the counts as {"/path": n, ...}.
func (t *Tracker) Stats() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.mu.Lock()
		defer t.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(t.seen)
	})
}
