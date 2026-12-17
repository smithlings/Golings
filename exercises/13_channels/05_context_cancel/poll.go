// I AM NOT DONE

// A context.Context carries a cancellation signal (and a deadline) from the
// caller down to the work. By convention it is always the first parameter,
// named ctx. ctx.Done() is a channel that closes when the work should stop,
// and ctx.Err() then says why (context.Canceled or context.DeadlineExceeded).
//
// Long-running loops select on ctx.Done() next to their real work:
//
//	ticker := time.NewTicker(time.Minute)
//	defer ticker.Stop()
//	for {
//		select {
//		case <-ctx.Done():
//			return ctx.Err()
//		case <-ticker.C:
//			flushMetrics()
//		}
//	}
//
// TODO:
//  1. Run the exercise: Poll ignores its context and keeps polling after
//     the caller's deadline.
//  2. Wait between checks with a time.Ticker in a select, and return
//     ctx.Err() as soon as ctx is done.
//
// Ask yourself: Which blocking call in this loop would ignore cancellation
// without the select?
package contextcancel

import (
	"context"
	"time"
)

// Poll calls ready every interval until it returns true or ctx is done.
func Poll(ctx context.Context, interval time.Duration, ready func() bool) error {
	for {
		if ready() {
			return nil
		}
		time.Sleep(interval)
	}
}
