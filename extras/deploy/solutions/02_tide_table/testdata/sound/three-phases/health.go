// Sound: one phase in place of two flags, and atomics in place of a mutex.

package tides

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"
)

const (
	starting int32 = iota
	working
	stopping
)

// Health knows how the program is.
type Health struct {
	ping       func(ctx context.Context) error
	stuckAfter time.Duration

	phase atomic.Int32
	round atomic.Pointer[time.Time]
}

// NewHealth returns a Health for a program that has just begun. ping asks the database whether it is there.
func NewHealth(ping func(ctx context.Context) error, stuckAfter time.Duration) *Health {
	return &Health{ping: ping, stuckAfter: stuckAfter}
}

// Started is called once, when the table is read.
func (h *Health) Started() {
	h.round.Store(new(time.Now()))
	h.phase.CompareAndSwap(starting, working)
}

// Beat is called by the worker each time it goes round.
func (h *Health) Beat() {
	h.round.Store(new(time.Now()))
}

// Stopping is called once, when the program has been asked to stop.
func (h *Health) Stopping() {
	h.phase.Store(stopping)
}

// Live answers GET /livez. It says no only when a new start would help.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) {
	if h.phase.Load() == working && time.Since(*h.round.Load()) > h.stuckAfter {
		http.Error(w, "worker stuck", http.StatusServiceUnavailable)
	}
}

// Ready answers GET /readyz.
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) {
	switch h.phase.Load() {
	case stopping:
		http.Error(w, "stopping", http.StatusServiceUnavailable)
		return
	case starting:
		http.Error(w, "starting", http.StatusServiceUnavailable)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 800*time.Millisecond)
	defer cancel()
	if h.ping(ctx) != nil {
		http.Error(w, "database", http.StatusServiceUnavailable)
	}
}
