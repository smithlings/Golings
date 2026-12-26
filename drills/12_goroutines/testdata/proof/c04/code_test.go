package c04

import (
	"sync/atomic"
	"testing"
)

func TestAverage(t *testing.T) {
	files := make([]string, 200)
	var right atomic.Int64
	Even(files, func(string) int { return 7 }, func(_ string, average int) {
		if average == 7 {
			right.Add(1)
		}
	})
	if right.Load() != 200 {
		t.Errorf("%d of 200 pictures got the average", right.Load())
	}
}
