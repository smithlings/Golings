package atomiccounter

import (
	"runtime"
	"sync"
	"testing"
)

func TestTakeStartsAgain(t *testing.T) {
	var stats Stats
	for _, failed := range []bool{false, true, false} {
		stats.Record(failed)
	}
	if requests, failures := stats.Take(); requests != 3 || failures != 1 {
		t.Errorf("Take() = %d, %d after 3 requests with 1 failure, want 3, 1", requests, failures)
	}
	if requests, failures := stats.Take(); requests != 0 || failures != 0 {
		t.Errorf("a second Take() = %d, %d with nothing recorded in between, want 0, 0", requests, failures)
	}
}

func TestConcurrentRecord(t *testing.T) {
	var stats Stats
	var wg sync.WaitGroup
	for i := range 500 {
		wg.Go(func() { stats.Record(i%5 == 0) })
	}
	wg.Wait()
	if requests, failures := stats.Take(); requests != 500 || failures != 100 {
		t.Errorf("Take() = %d, %d after 500 requests with 100 failures, want 500, 100", requests, failures)
	}
}

// TestNothingIsLostDuringTake plays many short rounds. Whether a Record lands
// between two steps of Take is luck, but one lost update in one round is enough.
func TestNothingIsLostDuringTake(t *testing.T) {
	// More threads than goroutines need, also on a machine with one CPU: the
	// system then interrupts Take at any point.
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(max(4, runtime.GOMAXPROCS(0))))

	const rounds, handlers, each = 40, 8, 2000
	for round := range rounds {
		requests, failures := takeWhileRecording(handlers, each)
		if requests != handlers*each || failures != handlers*each {
			t.Fatalf("round %d: the Takes add up to %d requests and %d failures, want %d of each: a Record that ran between two steps of Take was lost or counted twice",
				round+1, requests, failures, handlers*each)
		}
	}
}

// takeWhileRecording calls Take again and again while handlers record, and
// returns the sum of all results.
func takeWhileRecording(handlers, each int) (requests, failures int64) {
	var stats Stats
	var wg sync.WaitGroup
	for range handlers {
		wg.Go(func() {
			for range each {
				stats.Record(true)
			}
		})
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()

	take := func() {
		r, f := stats.Take()
		requests, failures = requests+r, failures+f
	}
	for running := true; running; {
		take()
		select {
		case <-done:
			running = false
		default:
		}
	}
	take()
	return requests, failures
}
