// A context.Context carries a cancellation signal (and a deadline) from the
// caller down to the work. By convention it is always the first parameter,
// named ctx. ctx.Done() is a channel that closes when the work should stop,
// and ctx.Err() then says why (context.Canceled or context.DeadlineExceeded).
//
// Long-running loops select on ctx.Done() next to their real work:
//
//	for {
//		select {
//		case <-ctx.Done():
//			return ctx.Err()
//		case job := <-jobs:
//			run(job)
//		}
//	}
//
// The time package also has a type that delivers a value on a channel at
// a fixed interval. It must be stopped when you are done with it.
//
// Ask yourself: Which blocking call in this loop would ignore cancellation
// without the select?
//
// Done when: Poll calls ready at once and then once per interval, and returns
// nil when ready reports true. Once ctx is done, also in the middle of an
// interval, it stops checking and returns ctx.Err().
package contextcancel

import (
	"context"
	"time"
)

// Poll calls ready every interval until it returns true or ctx is done.
func Poll(ctx context.Context, interval time.Duration, ready func() bool) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if ready() {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
