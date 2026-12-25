// Wrong: copies each HostStats, but the copies still share the Latencies slice.

package mixedracestats

import (
	"sync"
	"time"
)

// HostStats is what the monitor knows about one host.
type HostStats struct {
	Host     string
	Checks   int   // probes so far
	Failures int   // probes that failed
	Streak   int   // failures in a row; 0 once the host answers again
	LastErr  error // the most recent failure, kept after recovery

	// Latencies holds the most recent successful probe times, at most
	// the aggregator's window of them. Once full, the oldest is
	// overwritten, so the order is not the order they arrived in.
	Latencies []time.Duration
	next      int // where the next latency goes once Latencies is full
}

// Uptime is the share of probes that succeeded, 0 to 1.
func (h *HostStats) Uptime() float64 {
	if h.Checks == 0 {
		return 0
	}
	return float64(h.Checks-h.Failures) / float64(h.Checks)
}

// Snapshot is the state of every host at the end of a round.
type Snapshot struct {
	Round int
	Hosts map[string]*HostStats
}

// Aggregator collects probe results. It is safe for concurrent use.
type Aggregator struct {
	mu     sync.Mutex
	window int
	round  int
	hosts  map[string]*HostStats
}

// NewAggregator returns an Aggregator that keeps the last window
// latencies of each host for percentiles. window must be at least 1.
func NewAggregator(window int) *Aggregator {
	return &Aggregator{window: max(window, 1), hosts: make(map[string]*HostStats)}
}

// Record adds one probe result.
func (a *Aggregator) Record(r Result) {
	a.mu.Lock()
	defer a.mu.Unlock()
	h, ok := a.hosts[r.Host]
	if !ok {
		h = &HostStats{Host: r.Host, Latencies: make([]time.Duration, 0, a.window)}
		a.hosts[r.Host] = h
	}
	h.Checks++
	if !r.Up() {
		h.Failures++
		h.Streak++
		h.LastErr = r.Err
		return
	}
	h.Streak = 0
	if len(h.Latencies) < a.window {
		h.Latencies = append(h.Latencies, r.Latency)
		return
	}
	h.Latencies[h.next] = r.Latency
	h.next = (h.next + 1) % a.window
}

// EndRound marks the end of a round of probes.
func (a *Aggregator) EndRound() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.round++
}

// Snapshot returns the current state. It copies each host's stats, not
// just the map: the map holds pointers, and a copied pointer still points
// at the HostStats that Record goes on updating after the lock is
// released. The caller owns everything it gets back.
func (a *Aggregator) Snapshot() Snapshot {
	a.mu.Lock()
	defer a.mu.Unlock()
	hosts := make(map[string]*HostStats, len(a.hosts))
	for name, h := range a.hosts {
		c := *h
		hosts[name] = &c
	}
	return Snapshot{Round: a.round, Hosts: hosts}
}
