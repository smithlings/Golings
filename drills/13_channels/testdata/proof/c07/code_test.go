package c07

import (
	"runtime"
	"sync/atomic"
	"testing"
)

func TestWorkersStay(t *testing.T) {
	before := runtime.NumGoroutine()
	var fed atomic.Int64
	for range 20 {
		FeedAll([]string{"a", "b", "c", "d"}, func(string) { fed.Add(1) })
	}
	if fed.Load() != 80 {
		t.Errorf("fed %d tanks", fed.Load())
	}
	if got := runtime.NumGoroutine() - before; got < 60 {
		t.Errorf("%d goroutines left over, want 60", got)
	}
}
