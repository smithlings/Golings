// Wrong: /livez says no when the database is away, so all copies are started again for nothing.

package tides

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Health knows how the program is.
type Health struct {
	ping       func(ctx context.Context) error
	stuckAfter time.Duration

	mu       sync.Mutex
	started  bool
	stopping bool
	lastBeat time.Time
}

// NewHealth returns a Health for a program that has just begun. ping asks the database whether it is there.
func NewHealth(ping func(ctx context.Context) error, stuckAfter time.Duration) *Health {
	return &Health{ping: ping, stuckAfter: stuckAfter}
}

// Started is called once, when the table is read.
func (h *Health) Started() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.started, h.lastBeat = true, time.Now()
}

// Beat is called by the worker each time it goes round.
func (h *Health) Beat() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastBeat = time.Now()
}

// Stopping is called once, when the program has been asked to stop.
func (h *Health) Stopping() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopping = true
}

// Live answers GET /livez. It says no only when a new start would help.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	stuck := h.started && !h.stopping && time.Since(h.lastBeat) > h.stuckAfter
	h.mu.Unlock()
	if stuck || h.ping(r.Context()) != nil {
		http.Error(w, "worker stuck", http.StatusServiceUnavailable)
	}
}

// Ready answers GET /readyz.
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	h.mu.Lock()
	started, stopping := h.started, h.stopping
	h.mu.Unlock()
	switch {
	case stopping:
		http.Error(w, "stopping", http.StatusServiceUnavailable)
		return
	case !started:
		http.Error(w, "starting", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 800*time.Millisecond)
	defer cancel()
	if h.ping(ctx) != nil {
		http.Error(w, "database", http.StatusServiceUnavailable)
	}
}
