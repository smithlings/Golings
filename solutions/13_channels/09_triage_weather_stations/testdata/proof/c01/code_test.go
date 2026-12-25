package c01

import (
	"fmt"
	"strings"
	"testing"
	"testing/synctest"
)

// stuck reports whether f leaves a goroutine that can never go on.
func stuck(t *testing.T, f func()) (yes bool) {
	defer func() {
		if p := recover(); p != nil {
			if yes = strings.HasPrefix(fmt.Sprint(p), "deadlock"); !yes {
				panic(p)
			}
		}
	}()
	synctest.Test(t, func(*testing.T) { f() })
	return false
}

// evening returns the channels of three stations after the drivers closed them.
func evening() []<-chan Reading {
	var stations []<-chan Reading
	for range 3 {
		ch := make(chan Reading, 4)
		for range 4 {
			ch <- Reading{Celsius: 1}
		}
		close(ch)
		stations = append(stations, ch)
	}
	return stations
}

func TestTheReaderDecides(t *testing.T) {
	n := 0
	if stuck(t, func() {
		for range Merge(evening()) {
			n++
		}
	}) || n != 12 {
		t.Errorf("read to the end: %d readings, want 12 and nothing left over", n)
	}
	if !stuck(t, func() { <-Merge(evening()) }) {
		t.Error("stopped after one reading: every goroutine ended")
	}
}
