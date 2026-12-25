// I AM NOT DONE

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
	"time"
)

// Health knows how the program is.
type Health struct {
	ping       func(ctx context.Context) error
	stuckAfter time.Duration
	started    bool
}

// NewHealth returns a Health for a program that has just begun. ping asks the database whether it is there.
func NewHealth(ping func(ctx context.Context) error, stuckAfter time.Duration) *Health {
	return &Health{ping: ping, stuckAfter: stuckAfter}
}

// Started is called once, when the table is read.
func (h *Health) Started() { h.started = true }

// Beat is called by the worker each time it goes round.
func (h *Health) Beat() {}

// Stopping is called once, when the program has been asked to stop.
func (h *Health) Stopping() {}

// Live answers GET /livez.
func (h *Health) Live(w http.ResponseWriter, r *http.Request) { h.check(w, r) }

// Ready answers GET /readyz.
func (h *Health) Ready(w http.ResponseWriter, r *http.Request) { h.check(w, r) }

func (h *Health) check(w http.ResponseWriter, r *http.Request) {
	if !h.started {
		http.Error(w, "starting", http.StatusServiceUnavailable)
		return
	}
	if err := h.ping(r.Context()); err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
}
