package atomiccounter

import (
	"sync"
	"testing"
)

func TestConcurrentRecord(t *testing.T) {
	var stats Stats
	var wg sync.WaitGroup
	for i := range 500 {
		wg.Go(func() { stats.Record(i%5 == 0) })
	}
	wg.Wait()
	if got := stats.Requests(); got != 500 {
		t.Errorf("Requests() = %d, want 500", got)
	}
	if got := stats.Failures(); got != 100 {
		t.Errorf("Failures() = %d, want 100", got)
	}
}
