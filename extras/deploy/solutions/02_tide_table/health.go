// A service tells fishermen the tides. Eight copies of it run, on computers that nobody looks at. A program, the
// manager, asks each copy every few seconds how it is, at two addresses:
//
//   - /livez: "Are you still working at all?" If the answer is no a few times, the manager stops this copy and starts
//     a new one.
//   - /readyz: "Shall I send you requests?" If the answer is no, it sends them to the other copies until the answer is
//     yes again. Nobody is stopped.
//
// The answer yes is the status 200, and no is 503. The code below gives the same answer to both questions, because
// "healthy is healthy". On Tuesday the database was away for two minutes, and the tides were gone for twenty.
//
// At its start a copy reads a large table, for up to two minutes. After that, a worker goes round and round and brings the
// table up to date. Once this worker got stuck, and the copy gave old tides for a whole night. The README of the pack
// has a section "Alive and ready" (extras/deploy/README.md).
//
// Ask yourself: Of each thing that can go wrong here, does a new start make it better?
//
// Done when: the handlers Live and Ready of a Health from NewHealth give these answers. Started, Beat and Stopping
// tell it what happens in the program, and all of them can be called at the same time.
//
//	                                            Live  Ready
//	the table is being read (before Started)    200   503
//	all is well                                 200   200
//	the database does not answer                200   503
//	the worker is stuck                         503   any
//	the program is stopping (after Stopping)    200   503
//
// And this holds too:
//
//   - The worker is stuck when longer than stuckAfter has passed since the last Beat, or since Started if
//     there was none yet. Before Started and after Stopping, nobody expects a Beat.
//   - After Stopping, Ready says no for good, also when Started comes only then.
//   - Only Ready asks the database, by calling ping. It answers within a second, also when the database keeps
//     silent. ping stops when its ctx ends. It may use the last answer again for up to half a second.
//   - While some Ready wait for the database, Live, Beat and all others are back at once.
//   - The text of an answer 503 says in a word or two what is wrong. It does not have the text of the error
//     from the database, which can hold addresses and names.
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
	if stuck {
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
