package c04

import (
	"runtime"
	"testing"
	"testing/synctest"
	"time"
)

func TestAlarmsOnlyAfterSilence(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		readings := make(chan float64)
		alarms := 0
		go Watch(readings, func() { alarms++ })
		for range 5 {
			time.Sleep(9 * time.Minute)
			readings <- 1
		}
		synctest.Wait()
		if alarms != 0 {
			t.Errorf("%d alarms while readings came", alarms)
		}
		time.Sleep(25 * time.Minute)
		synctest.Wait()
		if alarms != 2 {
			t.Errorf("%d alarms in 25 quiet minutes, want 2", alarms)
		}
		close(readings)
	})
}

func TestOldTimersAreCollected(t *testing.T) {
	readings := make(chan float64)
	done := make(chan bool)
	go func() {
		Watch(readings, func() {})
		done <- true
	}()
	heap := func() uint64 {
		var m runtime.MemStats
		runtime.GC()
		runtime.GC()
		runtime.ReadMemStats(&m)
		return m.HeapAlloc
	}
	before := heap()
	for range 200_000 {
		readings <- 1
	}
	if after := heap(); after > before+5<<20 {
		t.Errorf("the heap grew from %d to %d bytes", before, after)
	}
	close(readings)
	<-done
}
