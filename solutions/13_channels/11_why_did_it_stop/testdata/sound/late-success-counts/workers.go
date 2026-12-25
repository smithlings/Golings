// Sound: when every worker returns nil, the night is a success, even after the limit.

package whydiditstop

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// ErrTooSlow means that the workers did not finish within the limit.
var ErrTooSlow = errors.New("took too long")

// Worker is one part of the import.
type Worker struct {
	Name    string
	Run     func(ctx context.Context) error
	Release func(ctx context.Context) // gives back what Run has claimed
}

// RunAll runs the workers at the same time and stops them all when one fails
// or when limit has passed. The error says what happened first.
func RunAll(ctx context.Context, limit time.Duration, workers []Worker) error {
	timed, cancel := context.WithTimeoutCause(ctx, limit, fmt.Errorf("%w: limit %v", ErrTooSlow, limit))
	defer cancel()
	run, stop := context.WithCancelCause(timed)
	defer stop(nil)

	var failed atomic.Bool
	var wg sync.WaitGroup
	for _, w := range workers {
		wg.Go(func() {
			if err := w.Run(run); err != nil {
				failed.Store(true)
				// Only the first call counts, so a worker that was stopped
				// cannot replace the reason with its own "canceled".
				stop(fmt.Errorf("worker %s: %w", w.Name, err))
			}
		})
	}
	wg.Wait()
	var err error
	if failed.Load() { // otherwise they all succeeded, however late
		err = context.Cause(run)
	}

	for _, w := range workers {
		release(ctx, w)
	}
	return err
}

// release calls w.Release with a context that outlives the cancelled ctx.
func release(ctx context.Context, w Worker) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	w.Release(ctx)
}
