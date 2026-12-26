// Sound: spares the database and uses its last answer again for a moment, with a lock of its own.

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

	pingMu  sync.Mutex
	pinged  time.Time
	pingErr error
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
	ctx, cancel := context.WithTimeout(r.Context(), 700*time.Millisecond)
	defer cancel()
	if h.asked(ctx) != nil {
		http.Error(w, "no database", http.StatusServiceUnavailable)
	}
}

// asked spares the database: an answer holds for 100 milliseconds.
func (h *Health) asked(ctx context.Context) error {
	h.pingMu.Lock()
	defer h.pingMu.Unlock()
	if time.Since(h.pinged) > 100*time.Millisecond {
		h.pingErr, h.pinged = h.ping(ctx), time.Now()
	}
	return h.pingErr
}
