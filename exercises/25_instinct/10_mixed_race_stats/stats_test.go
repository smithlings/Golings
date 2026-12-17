package mixedracestats

import (
	"slices"
	"testing"
	"time"
)

func ms(n int) time.Duration { return time.Duration(n) * time.Millisecond }

func TestAggregatorCounts(t *testing.T) {
	a := NewAggregator(5)
	for _, r := range []Result{
		{Host: "a", Latency: ms(10)},
		{Host: "a", Err: errRefused},
		{Host: "a", Err: errRefused},
		{Host: "b", Latency: ms(30)},
	} {
		a.Record(r)
	}
	a.EndRound()
	s := a.Snapshot()
	if s.Round != 1 {
		t.Errorf("Round = %d after one EndRound, want 1", s.Round)
	}
	h := s.Hosts["a"]
	if h == nil {
		t.Fatal(`snapshot has no host "a"`)
	}
	if h.Checks != 3 || h.Failures != 2 || h.Streak != 2 || h.LastErr != errRefused {
		t.Errorf("host a = %d checks, %d failures, streak %d, last error %v, want 3, 2, 2, %v",
			h.Checks, h.Failures, h.Streak, h.LastErr, errRefused)
	}
	if got := h.Uptime(); got < 0.33 || got > 0.34 {
		t.Errorf("host a uptime = %.3f, want 1/3", got)
	}

	a.Record(Result{Host: "a", Latency: ms(20)})
	if h := a.Snapshot().Hosts["a"]; h.Streak != 0 || h.LastErr != errRefused {
		t.Errorf("after recovery streak = %d, last error %v, want 0 and the old error kept", h.Streak, h.LastErr)
	}
}

func TestAggregatorWindow(t *testing.T) {
	a := NewAggregator(3)
	for _, n := range []int{10, 20, 30, 40, 50} {
		a.Record(Result{Host: "a", Latency: ms(n)})
	}
	got := slices.Sorted(slices.Values(a.Snapshot().Hosts["a"].Latencies))
	if want := []time.Duration{ms(30), ms(40), ms(50)}; !slices.Equal(got, want) {
		t.Errorf("kept latencies %v, want the last 3: %v", got, want)
	}
}
