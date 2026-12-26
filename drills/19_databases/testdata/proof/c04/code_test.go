package c04

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestTenSeconds(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		conns := make(chan struct{}, 10) // as SetMaxOpenConns(10) does
		s := &Store{Price: func(context.Context, int) (int, error) {
			conns <- struct{}{}
			defer func() { <-conns }()
			time.Sleep(20 * time.Millisecond)
			return 250, nil
		}}
		start := time.Now()
		if _, err := s.Prices(t.Context(), make([]int, 5000)); err != nil {
			t.Error(err)
		}
		if took := time.Since(start); took != 10*time.Second {
			t.Errorf("took %v, want 10s", took)
		}
	})
}
