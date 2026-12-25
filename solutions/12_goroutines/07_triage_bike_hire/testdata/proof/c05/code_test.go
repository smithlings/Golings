package c05

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// loads counts how often the stations are asked in the first ten minutes.
func loads(t *testing.T, calls int) int64 {
	var n atomic.Int64
	synctest.Test(t, func(t *testing.T) {
		var stop atomic.Bool
		var m Map
		for range calls {
			m.KeepFresh(func() map[string]int {
				if stop.Load() {
					runtime.Goexit() // the loop has no end of its own
				}
				n.Add(1)
				return map[string]int{"Harbour": 4}
			})
		}
		time.Sleep(10*time.Minute - time.Second)
		stop.Store(true)
		time.Sleep(time.Minute) // lets every loop reach load once more and leave
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.bikes["Harbour"] != 4 {
			t.Errorf("bikes = %v", m.bikes)
		}
	})
	return n.Load()
}

func TestEachCallAddsALoop(t *testing.T) {
	if got := loads(t, 1); got != 10 {
		t.Errorf("one call: %d loads", got)
	}
	if got := loads(t, 50); got != 500 {
		t.Errorf("fifty calls: %d loads", got)
	}
}
