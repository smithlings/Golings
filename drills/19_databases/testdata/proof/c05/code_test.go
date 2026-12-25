package c05

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestProxyGivesUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		stored := 0
		s := &Store{Insert: func(ctx context.Context, _ Seed) error {
			select {
			case <-time.After(10 * time.Millisecond):
				stored++
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		}}
		start := time.Now()
		if err := s.Import(t.Context(), make([]Seed, 3000)); err != nil || time.Since(start) != 30*time.Second {
			t.Errorf("%v after %v", err, time.Since(start))
		}
		stored = 0
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		err := s.Import(ctx, make([]Seed, 3000))
		if !errors.Is(err, context.DeadlineExceeded) || stored < 990 || stored > 1000 {
			t.Errorf("%v with %d lines stored", err, stored)
		}
	})
}
