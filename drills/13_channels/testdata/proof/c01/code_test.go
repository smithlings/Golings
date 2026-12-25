package c01

import (
	"runtime"
	"testing"
)

func TestLeftOver(t *testing.T) {
	before := runtime.NumGoroutine()
	for range 50 {
		if _, found := TooWarm(10, func(tank int) float64 { return 28 }); !found {
			t.Fatal("no tank")
		}
	}
	if got := runtime.NumGoroutine() - before; got < 50 {
		t.Errorf("%d goroutines left over, want 50", got)
	}
}
