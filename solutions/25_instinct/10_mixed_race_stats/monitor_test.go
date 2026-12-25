package mixedracestats

import (
	"context"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// fakeFleet answers like the staging fleet: db-03, db-13, ... refuse
// every connection, and the others answer in 10ms to 70ms.
func fakeFleet(_ context.Context, host string) (time.Duration, error) {
	var n int
	for _, r := range host {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	if n%10 == 3 {
		return 0, errRefused
	}
	return ms(10 * (n%7 + 1)), nil
}

// TestMonitor runs the parts together, the way the monitor runs in
// production: several rounds over a fleet, with reports written as it
// goes.
func TestMonitor(t *testing.T) {
	var out strings.Builder
	m := &Monitor{
		Hosts: fleet(40),
		Pool:  &Pool{Workers: 8, Probe: fakeFleet},
		Stats: NewAggregator(2), // fewer than the rounds below, so old latencies are overwritten
		Out:   &out,
	}
	if err := m.Run(t.Context(), 6); err != nil {
		t.Fatalf("Run: %v", err)
	}

	reports := strings.SplitAfter(out.String(), "\n"+"round ")
	if len(reports) != 6 {
		t.Fatalf("got %d reports, want one per round (6):\n%s", len(reports), out.String())
	}
	if !strings.HasPrefix(out.String(), "round 1: 40 hosts, 0 down, 0 slow\n") {
		t.Errorf("first report starts %q, want round 1 with 40 hosts and none down yet (DOWN needs 3 failures in a row)",
			strings.SplitN(out.String(), "\n", 2)[0])
	}
	last := reports[len(reports)-1]
	if !strings.HasPrefix(last, "6: 40 hosts, 4 down, 0 slow\n") {
		t.Errorf("last report starts %q, want round 6 with 4 hosts down", strings.SplitN(last, "\n", 2)[0])
	}
	for _, want := range []string{
		"db-13.example.com  DOWN  up=  0.0%  last error: probe db-13.example.com: connection refused",
		"db-20.example.com  ok    up=100.0%  p50=70ms  p95=70ms",
	} {
		if !strings.Contains(last, want) {
			t.Errorf("last report has no line\n\t%s\nit was:\nround %s", want, last)
		}
	}
}

// blockingWriter holds up the first report until release is closed.
type blockingWriter struct {
	writing chan struct{} // closed when the first report is being written
	release chan struct{}
	started atomic.Bool
}

func (w *blockingWriter) Write(p []byte) (int, error) {
	if !w.started.Swap(true) {
		close(w.writing)
		<-w.release
	}
	return io.Discard.Write(p)
}

func TestNextRoundDoesNotWaitForReport(t *testing.T) {
	out := &blockingWriter{writing: make(chan struct{}), release: make(chan struct{})}
	hosts := fleet(4)
	var probes atomic.Int64
	secondRound := make(chan struct{})
	m := &Monitor{
		Hosts: hosts,
		Pool: &Pool{Workers: 2, Probe: func(ctx context.Context, host string) (time.Duration, error) {
			// The second round is complete once every host has answered twice.
			if probes.Add(1) == int64(2*len(hosts)) {
				close(secondRound)
			}
			return fakeFleet(ctx, host)
		}},
		Stats: NewAggregator(2),
		Out:   out,
	}
	done := make(chan error, 1)
	go func() { done <- m.Run(t.Context(), 2) }()

	<-out.writing
	select {
	case <-secondRound:
	case <-time.After(2 * time.Second): // only a failing run waits this long
		t.Errorf("the first report is still being written, and after 2s round 2 has made %d of its %d probes: the next round must not wait for the report", probes.Load()-int64(len(hosts)), len(hosts))
	}
	close(out.release)
	if err := <-done; err != nil {
		t.Errorf("Run: %v", err)
	}
}
