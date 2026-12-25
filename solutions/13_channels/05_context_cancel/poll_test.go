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
		start := time.Now()
		calls := 0
		err := Poll(t.Context(), time.Second, func() bool { calls++; return calls == 3 })
		if err != nil || calls != 3 {
			t.Errorf("Poll = %v after %d checks, want nil after 3", err, calls)
		}
		if took := time.Since(start); took != 2*time.Second {
			t.Errorf("3 checks with a 1s interval took %v, want 2s: the first check happens at once", took)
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

func TestPollStopsWhileWaiting(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		start := time.Now()
		checks := 0
		err := Poll(ctx, time.Hour, func() bool { checks++; return checks > 3 })
		if took := time.Since(start); took != 10*time.Second {
			t.Errorf("Poll with a 1h interval and a 10s deadline returned after %v, want 10s: the wait between checks must end too", took)
		}
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Poll = %v, want context.DeadlineExceeded", err)
		}
	})
}
