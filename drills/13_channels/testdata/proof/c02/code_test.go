package c02

import (
	"context"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func TestPumpBreaks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		beats := make(chan struct{})
		var alarms atomic.Int64
		Watch(t.Context(), beats, func() { alarms.Add(1) })
		for range 60 {
			time.Sleep(time.Second)
			beats <- struct{}{}
		}
		if alarms.Load() != 0 {
			t.Error("alarm while the pump runs")
		}
		time.Sleep(time.Hour)
		if n := alarms.Load(); n != 1 {
			t.Errorf("%d alarms", n)
		}
	})
}

func TestKeeperStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		Watch(ctx, make(chan struct{}), func() { t.Error("alarm after the end") })
		cancel()
		time.Sleep(time.Hour)
	})
}
