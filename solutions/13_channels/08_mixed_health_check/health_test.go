package healthcheck

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

var errUnhealthy = errors.New("503 from /healthz")

// check simulates a service: "db" is down, "search" hangs until its context
// ends, the rest answer after 100ms.
func check(running, peak *atomic.Int32) func(context.Context, string) error {
	return func(ctx context.Context, service string) error {
		now := running.Add(1)
		defer running.Add(-1)
		for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
		}
		switch service {
		case "db":
			return errUnhealthy
		case "search":
			<-ctx.Done()
			return ctx.Err()
		}
		select {
		case <-time.After(100 * time.Millisecond):
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func TestCheckAll(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		services := []string{"api", "db", "search", "cache", "queue", "auth"}
		var running, peak atomic.Int32
		start := time.Now()
		got := CheckAll(t.Context(), services, 2, time.Second, check(&running, &peak))

		if len(got) != len(services) {
			t.Fatalf("CheckAll returned %d results, want %d", len(got), len(services))
		}
		for i, r := range got {
			if r.Service != services[i] {
				t.Errorf("result %d is for %q, want %q: keep input order", i, r.Service, services[i])
			}
		}
		if !errors.Is(got[1].Err, errUnhealthy) {
			t.Errorf("db: Err = %v, want the check's error", got[1].Err)
		}
		if !errors.Is(got[2].Err, context.DeadlineExceeded) {
			t.Errorf("search: Err = %v, want context.DeadlineExceeded from the per-check timeout", got[2].Err)
		}
		for _, i := range []int{0, 3, 4, 5} {
			if got[i].Err != nil {
				t.Errorf("%s: Err = %v, want nil", services[i], got[i].Err)
			}
		}
		if p := peak.Load(); p > 2 {
			t.Errorf("%d checks ran at once, want at most 2", p)
		}
		if took := time.Since(start); took > 2*time.Second {
			t.Errorf("CheckAll took %v, but the hung check should stop after its 1s timeout", took)
		}
	})
}

func TestCheckAllCancelled(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		var calls atomic.Int32
		got := CheckAll(ctx, []string{"api", "db"}, 1, time.Second, func(context.Context, string) error {
			calls.Add(1)
			return nil
		})
		if calls.Load() != 0 {
			t.Errorf("check was called %d times on a cancelled context, want 0", calls.Load())
		}
		if len(got) != 2 || !errors.Is(got[0].Err, context.Canceled) || !errors.Is(got[1].Err, context.Canceled) {
			t.Errorf("CheckAll(cancelled) = %v, want context.Canceled for every service", got)
		}
	})
}

func TestCheckAllCancelledWhileWaitingForSlot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()

		// "api" and "db" take both slots and stay busy until ctx is done.
		// "cache" has to wait for a slot, and must never be checked.
		services := []string{"api", "db", "cache"}
		holding := make(chan string, len(services))
		var cacheStarted atomic.Bool
		checkFn := func(ctx context.Context, service string) error {
			if service == "cache" {
				cacheStarted.Store(true)
				return nil
			}
			holding <- service
			<-ctx.Done()
			return ctx.Err()
		}

		done := make(chan []Result, 1)
		go func() { done <- CheckAll(ctx, services, 2, time.Hour, checkFn) }()

		// Both slots are held.
		for range 2 {
			<-holding
		}
		// Every goroutine is now durably blocked: the two checks on ctx, and
		// CheckAll's wait for a free slot. Nothing has been cancelled yet.
		synctest.Wait()
		select {
		case <-done:
			t.Fatal("CheckAll returned before ctx was cancelled")
		default:
		}

		cancel()

		var got []Result
		select {
		case got = <-done:
		case <-time.After(time.Second): // fake clock, only a failure guard
			t.Fatal("CheckAll did not return after ctx was cancelled while waiting for a slot")
		}
		if cacheStarted.Load() {
			t.Error("check was called for cache, which was still waiting for a slot when ctx was cancelled")
		}
		if len(got) != len(services) {
			t.Fatalf("CheckAll returned %d results, want %d", len(got), len(services))
		}
		if !errors.Is(got[2].Err, context.Canceled) {
			t.Errorf("cache: Err = %v, want context.Canceled", got[2].Err)
		}
		if got[2].Service != "cache" {
			t.Errorf("result 2 is for %q, want \"cache\"", got[2].Service)
		}
	})
}
