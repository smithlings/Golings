package c03

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestSmallAndLargeOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := &Store{Price: func(context.Context, int) (int, error) {
			time.Sleep(5 * time.Millisecond)
			return 250, nil
		}}
		for n, want := range map[int]time.Duration{12: 60 * time.Millisecond, 100: 500 * time.Millisecond, 2000: 10 * time.Second} {
			start := time.Now()
			total, err := s.Total(t.Context(), make([]int, n))
			if took := time.Since(start); err != nil || total != 250*n || took != want {
				t.Errorf("%d bags: %d, %v, after %v", n, total, err, took)
			}
		}
	})
}
