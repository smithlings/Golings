package c03

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestExactlyAHundred(t *testing.T) {
	var promo Promo
	var free atomic.Int64
	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			if promo.Free() {
				free.Add(1)
			}
		})
	}
	wg.Wait()
	if got := free.Load(); got != 100 {
		t.Errorf("%d free rides", got)
	}
}
