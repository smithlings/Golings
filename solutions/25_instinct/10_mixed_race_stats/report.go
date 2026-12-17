package mixedracestats

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"time"
)

// Reporter renders a Snapshot as a plain-text table for the on-call
// channel:
//
//	round 5: 40 hosts, 4 down, 1 slow
//	db-00.example.com  ok    up=100.0%  p50=10ms  p95=10ms
//	db-03.example.com  DOWN  up=  0.0%  last error: probe db-03...: refused
type Reporter struct {
	DownAfter int           // failures in a row before a host is DOWN; 0 means 3
	SlowAbove time.Duration // p95 above this is SLOW; 0 means 500ms
}

// Status returns "DOWN", "SLOW" or "ok" for h.
func (r Reporter) Status(h *HostStats) string {
	downAfter, slowAbove := r.DownAfter, r.SlowAbove
	if downAfter <= 0 {
		downAfter = 3
	}
	if slowAbove <= 0 {
		slowAbove = 500 * time.Millisecond
	}
	switch {
	case h.Streak >= downAfter:
		return "DOWN"
	case percentile(h.Latencies, 0.95) > slowAbove:
		return "SLOW"
	default:
		return "ok"
	}
}

// Render writes the table for s to w, hosts in name order.
func (r Reporter) Render(w io.Writer, s Snapshot) error {
	names := slices.Sorted(maps.Keys(s.Hosts))
	status := make(map[string]string, len(names))
	width, down, slow := 0, 0, 0
	for _, name := range names {
		st := r.Status(s.Hosts[name])
		status[name] = st
		width = max(width, len(name))
		switch st {
		case "DOWN":
			down++
		case "SLOW":
			slow++
		}
	}

	if _, err := fmt.Fprintf(w, "round %d: %d hosts, %d down, %d slow\n", s.Round, len(names), down, slow); err != nil {
		return fmt.Errorf("render round %d: %w", s.Round, err)
	}
	for _, name := range names {
		h := s.Hosts[name]
		line := fmt.Sprintf("%-*s  %-4s  up=%5.1f%%", width, name, status[name], 100*h.Uptime())
		if status[name] == "DOWN" {
			line += fmt.Sprintf("  last error: %v", h.LastErr)
		} else {
			line += fmt.Sprintf("  p50=%v  p95=%v", percentile(h.Latencies, 0.50), percentile(h.Latencies, 0.95))
		}
		if _, err := fmt.Fprintln(w, line); err != nil {
			return fmt.Errorf("render round %d: %w", s.Round, err)
		}
	}
	return nil
}

// percentile returns the nearest-rank percentile p (0 < p <= 1) of
// latencies, which may be in any order. It does not modify latencies.
func percentile(latencies []time.Duration, p float64) time.Duration {
	if len(latencies) == 0 {
		return 0
	}
	sorted := slices.Sorted(slices.Values(latencies))
	rank := int(p*float64(len(sorted))+0.999999) - 1
	return sorted[max(min(rank, len(sorted)-1), 0)]
}
