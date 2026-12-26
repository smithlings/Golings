// "context canceled" in a log says that somebody stopped the work, and not who,
// or why.
//
// A context can carry the reason. Whoever cancels passes an error, the cause,
// and everyone who holds the context, or one made from it, can read it:
//
//	ctx, stop := context.WithCancelCause(parent)
//	stop(errDiskFull)
//	ctx.Err()          // context.Canceled, as always
//	context.Cause(ctx) // errDiskFull, or nil as long as nothing has stopped ctx
//
// Only the first cause counts, later ones are ignored.
//
// Clean-up often has to run after ctx is over. context.WithoutCancel(ctx) keeps
// the values of ctx, such as a trace ID, and does not end when ctx does. Give it a
// time limit of its own:
//
//	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
//
// RunAll runs the workers of a nightly import. On most bad nights the log
// says "worker api: context canceled", and api is never the one that broke.
//
// Ask yourself: Which of these contexts is already over when Release runs?
//
// Done when:
//
//   - RunAll runs every Worker at the same time and waits for all of them. When
//     each of them returns nil in time, RunAll returns nil.
//   - When a worker fails, the others are stopped. RunAll returns the first
//     failure in time, wrapped, with the name of that worker.
//   - When the limit or the caller stops the workers, the error wraps the cause:
//     ErrTooSlow, or what the caller gave.
//   - A worker that is stopped finds the same reason with context.Cause on the
//     ctx it was given.
//   - After that, Release runs for every worker, whatever happened. Each gets a ctx
//     of its own that is not over yet, has the values of the caller's ctx, and ends
//     after 5 seconds.
package whydiditstop

import (
	"context"
	"errors"
	"fmt"
	"sync"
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
	// Like WithTimeout, with a cause for the moment when the limit has passed.
	timed, cancel := context.WithTimeoutCause(ctx, limit, ErrTooSlow)
	defer cancel()
	run, stop := context.WithCancelCause(timed)
	defer stop(nil)

	var wg sync.WaitGroup
	for _, w := range workers {
		wg.Go(func() {
			if err := w.Run(run); err != nil {
				// Only the first call counts, so a worker that was stopped
				// cannot replace the reason with its own "canceled".
				stop(fmt.Errorf("worker %s: %w", w.Name, err))
			}
		})
	}
	wg.Wait()
	err := context.Cause(run) // before stop and cancel run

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
