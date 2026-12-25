// Wrong: Ready holds the lock while it asks the database, so /livez is silent too, and the copy is started again.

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
	last     time.Time // zero before Started
	stopping bool
}

// NewHealth returns a Health for a program that has just begun. ping asks the database whether it is there.
func NewHealth(ping func(ctx context.Context) error, stuckAfter time.Duration) *Health {
	return &Health{ping: ping, stuckAfter: stuckAfter}
}

// Started is called once, when the table is read.
func (h *Health) Started() { h.Beat() }

// Beat is called by the worker each time it goes round.
func (h *Health) Beat() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.last = time.Now()
}

// Stopping is called once, when the program has been asked to stop.
func (h *Health) Stopping() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.stopping = true
}

func (h *Health) state() (started, stopping, stuck bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	started, stopping = !h.last.IsZero(), h.stopping
	return started, stopping, started && !stopping && time.Since(h.last) > h.stuckAfter
}

// Live answers GET /livez.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	if _, _, stuck := h.state(); stuck {
		http.Error(w, "stuck", http.StatusServiceUnavailable)
	}
}

// Ready answers GET /readyz.
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	started, stopping, _ := h.state()
	switch {
	case stopping:
		http.Error(w, "stopping", http.StatusServiceUnavailable)
		return
	case !started:
		http.Error(w, "starting", http.StatusServiceUnavailable)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 700*time.Millisecond)
	defer cancel()
	if h.ping(ctx) != nil {
		http.Error(w, "no database", http.StatusServiceUnavailable)
	}
}
