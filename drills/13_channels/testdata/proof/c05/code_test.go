package c05

import (
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestOneGoroutineForTheWholeDay(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		minutes := 0
		var lit atomic.Int64
		KeepLit(func(on bool) {
			if on {
				lit.Add(1)
			}
		}, func() int {
			if minutes++; minutes > 24*60 {
				runtime.Goexit()
			}
			return int(time.Since(start).Hours())
		})
		time.Sleep(25 * time.Hour)
		if n := lit.Load(); n != 12*60 {
			t.Errorf("lit for %d minutes", n)
		}
	})
}
