package contextcancel

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestPollReady(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := 0
		err := Poll(t.Context(), time.Second, func() bool { calls++; return calls == 3 })
		if err != nil || calls != 3 {
			t.Errorf("Poll = %v after %d checks, want nil after 3", err, calls)
		}
	})
}

func TestPollDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		calls := 0
		err := Poll(ctx, time.Second, func() bool {
			calls++
			return calls > 50 // the deadline should have stopped us long before
		})
		if calls > 50 {
			t.Fatalf("Poll kept polling after the 10s deadline (%d checks at 1s intervals)", calls)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Poll = %v, want context.DeadlineExceeded", err)
		}
	})
}
