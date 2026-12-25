package c02

import (
	"runtime"
	"testing"
)

func TestGoesOnAfterStop(t *testing.T) {
	temps, stop, saved := make(chan float64), make(chan struct{}), make(chan float64)
	go Record(temps, stop, func(d float64) {
		saved <- d
		runtime.Goexit() // the only way out
	})
	close(stop)
	for range 1000 {
		runtime.Gosched()
	}
	temps <- 25
	if d := <-saved; d != 25 {
		t.Errorf("saved %v", d)
	}
}
