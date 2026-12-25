package whydiditstop

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var (
	errFull     = errors.New("mailbox full")
	errFlush    = errors.New("flush failed")
	errShutdown = errors.New("server is shutting down")
)

type traceKey struct{}

// night builds workers and notes what happens to them.
type night struct {
	mu       sync.Mutex       // Release may run for several workers at once
	seen     map[string]error // what context.Cause said to a worker that was stopped
	released map[string]error // ctx.Err() at the start of each Release
	trace    map[string]any   // the caller's value, as Release sees it
	workers  []Worker
}

func newNight() *night {
	return &night{seen: map[string]error{}, released: map[string]error{}, trace: map[string]any{}}
}

func (n *night) add(name string, run func(ctx context.Context) error) {
	n.workers = append(n.workers, Worker{Name: name, Run: run, Release: func(ctx context.Context) {
		n.mu.Lock()
		defer n.mu.Unlock()
		n.released[name] = ctx.Err()
		n.trace[name] = ctx.Value(traceKey{})
	}})
}

// victim adds a worker that does nothing wrong and runs until it is stopped.
// When that happens it returns result, or ctx.Err() if result is nil.
func (n *night) victim(name string, result error) {
	cause := make(chan error, 1)
	n.add(name, func(ctx context.Context) error {
		select {
		case <-ctx.Done():
		case <-time.After(24 * time.Hour):
			return errors.New("nobody stopped this worker for 24 hours")
		}
		cause <- context.Cause(ctx)
		if result != nil {
			time.Sleep(time.Second)
			return result
		}
		return ctx.Err()
	})
	last := &n.workers[len(n.workers)-1]
	release := last.Release
	last.Release = func(ctx context.Context) {
		select {
		case err := <-cause:
			n.mu.Lock()
			n.seen[name] = err
			n.mu.Unlock()
		default:
		}
		release(ctx)
	}
}

func after(d time.Duration, err error) func(context.Context) error {
	return func(context.Context) error { time.Sleep(d); return err }
}

// check looks at everything that has to hold when a run was stopped by want.
func (n *night) check(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("RunAll = %v, want an error that wraps %q, the reason why everything stopped", err, want)
	}
	for name, cause := range n.seen {
		if !errors.Is(cause, want) {
			t.Errorf("worker %s was stopped, and context.Cause told it %q, want it to find %q there", name, cause, want)
		}
	}
	n.checkReleased(t)
}

func (n *night) checkReleased(t *testing.T) {
	t.Helper()
	for _, w := range n.workers {
		ctxErr, ok := n.released[w.Name]
		switch {
		case !ok:
			t.Errorf("Release of worker %s did not run before RunAll returned", w.Name)
		case ctxErr != nil:
			t.Errorf("Release of worker %s got a ctx that was already over (%v), so it cannot release anything", w.Name, ctxErr)
		case n.trace[w.Name] != "trace-81":
			t.Errorf("Release of worker %s got a ctx with the trace ID %v, want the caller's trace-81", w.Name, n.trace[w.Name])
		}
	}
}

func traced(t *testing.T) context.Context {
	return context.WithValue(t.Context(), traceKey{}, "trace-81")
}

func TestAllSucceed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNight()
		n.add("api", after(2*time.Second, nil))
		n.add("mail", after(3*time.Second, nil))
		start := time.Now()
		if err := RunAll(traced(t), time.Minute, n.workers); err != nil {
			t.Errorf("RunAll = %v with workers that all succeed, want nil", err)
		}
		if took := time.Since(start); took != 3*time.Second {
			t.Errorf("RunAll took %v for workers of 2s and 3s, want 3s: they run at the same time", took)
		}
		n.checkReleased(t)
	})
}

func TestFirstFailureWins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNight()
		n.victim("api", nil)
		n.victim("files", errFlush) // fails too, but only because it was stopped
		n.add("mail", after(2*time.Second, errFull))
		err := RunAll(traced(t), time.Minute, n.workers)
		n.check(t, err, errFull)
		if err != nil && !strings.Contains(err.Error(), "mail") {
			t.Errorf("RunAll = %q, want the name of the worker that failed first, mail", err)
		}
	})
}

func TestFailureThatIsAContextError(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNight()
		n.victim("api", nil)
		// A request inside this worker had a time limit of its own.
		n.add("mail", after(2*time.Second, context.DeadlineExceeded))
		err := RunAll(traced(t), time.Minute, n.workers)
		n.check(t, err, context.DeadlineExceeded)
		if err != nil && !strings.Contains(err.Error(), "mail") {
			t.Errorf("RunAll = %q, want the name of the worker that failed first, mail", err)
		}
		if errors.Is(err, ErrTooSlow) {
			t.Errorf("RunAll = %q after 2s of a 1m limit, want no ErrTooSlow: only one request inside mail was too slow", err)
		}
	})
}

func TestTooSlow(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := newNight()
		n.victim("api", nil)
		n.victim("files", errFlush)
		n.check(t, RunAll(traced(t), time.Minute, n.workers), ErrTooSlow)
	})
}

func TestCallerStops(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithCancelCause(traced(t))
		time.AfterFunc(5*time.Second, func() { stop(errShutdown) })
		n := newNight()
		n.victim("api", nil)
		n.victim("files", errFlush)
		n.check(t, RunAll(ctx, time.Minute, n.workers), errShutdown)
	})
}

func TestReleasesThatHang(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var mu sync.Mutex
		took := map[string]time.Duration{}
		var workers []Worker
		for _, name := range []string{"lock", "disk"} {
			workers = append(workers, Worker{Name: name, Run: after(time.Second, errFull), Release: func(ctx context.Context) {
				start := time.Now()
				select {
				case <-ctx.Done():
				case <-time.After(time.Hour):
				}
				mu.Lock()
				defer mu.Unlock()
				took[name] = time.Since(start)
			}})
		}
		start := time.Now()
		RunAll(traced(t), time.Minute, workers)
		if total := time.Since(start); total > 11*time.Second {
			t.Errorf("RunAll took %v, want at most 11s: 1s of work, and 5s for each of the two workers whose Release hangs", total)
		}
		for _, w := range workers {
			if took[w.Name] != 5*time.Second {
				t.Errorf("the ctx of Release of worker %s ended after %v, want 5s for each worker", w.Name, took[w.Name])
			}
		}
	})
}
