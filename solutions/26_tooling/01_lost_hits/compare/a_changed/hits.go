package losthits

import (
	"maps"
	"sync"
)

// Hits counts requests per path. The zero value is ready to use.
type Hits struct {
	mu     sync.Mutex
	counts map[string]int
}

// Hit records one request for path.
func (h *Hits) Hit(path string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.counts == nil {
		h.counts = make(map[string]int)
	}
	h.counts[path]++
}

// Count returns the number of requests recorded for path.
func (h *Hits) Count(path string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.counts[path]
}

// Snapshot returns a copy of every count, as they were at one moment.
func (h *Hits) Snapshot() map[string]int {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.counts == nil {
		return map[string]int{}
	}
	return maps.Clone(h.counts)
}
