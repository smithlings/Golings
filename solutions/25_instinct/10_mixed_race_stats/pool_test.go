package mixedracestats

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var errRefused = errors.New("connection refused")

func fleet(n int) []string {
	out := make([]string, n)
	for i := range n {
		out[i] = fmt.Sprintf("db-%02d.example.com", i)
	}
	return out
}

func TestPoolProbesEveryHostOnce(t *testing.T) {
	var inFlight, peak atomic.Int64
	p := &Pool{Workers: 3, Probe: func(ctx context.Context, host string) (time.Duration, error) {
		n := inFlight.Add(1)
		defer inFlight.Add(-1)
		for {
			old := peak.Load()
			if n <= old || peak.CompareAndSwap(old, n) {
				break
			}
		}
		time.Sleep(time.Millisecond) // real sleep: let probes overlap so the limit is tested
		return 10 * time.Millisecond, nil
	}}
	var got []string
	for r := range p.Check(t.Context(), 1, fleet(20)) {
		if r.Round != 1 || !r.Up() {
			t.Errorf("result %+v, want round 1 and up", r)
		}
		got = append(got, r.Host)
	}
	slices.Sort(got)
	if !slices.Equal(got, fleet(20)) {
		t.Errorf("probed %v, want every host of the fleet exactly once", got)
	}
	if peak.Load() > 3 {
		t.Errorf("%d probes ran at once, want at most Workers = 3", peak.Load())
	}
}

func TestPoolLabelsErrors(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := &Pool{Timeout: time.Second, Probe: func(ctx context.Context, host string) (time.Duration, error) {
			if host == "slow.example.com" {
				<-ctx.Done()
				return 0, ctx.Err()
			}
			return 0, errRefused
		}}
		for r := range p.Check(t.Context(), 1, []string{"slow.example.com", "gone.example.com"}) {
			switch r.Host {
			case "slow.example.com":
				if !errors.Is(r.Err, ErrTimeout) {
					t.Errorf("slow host error = %v, want it to wrap ErrTimeout", r.Err)
				}
			case "gone.example.com":
				if !errors.Is(r.Err, errRefused) || errors.Is(r.Err, ErrTimeout) {
					t.Errorf("refused host error = %v, want it to wrap the probe's error and not ErrTimeout", r.Err)
				}
			}
		}
	})
}

func TestPoolStopsOnCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var calls atomic.Int64
	p := &Pool{Workers: 2, Probe: func(ctx context.Context, host string) (time.Duration, error) {
		calls.Add(1)
		return 0, ctx.Err()
	}}
	for range p.Check(ctx, 1, fleet(100)) {
	}
	if calls.Load() > 2 {
		t.Errorf("%d probes ran after the context was cancelled, want at most one per worker", calls.Load())
	}
}
