// I AM NOT DONE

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
// A time.Ticker has a channel C that receives once per interval, so it
// can be one of the cases too. Call its Stop method when you are done.
//
// Ask yourself: Which blocking call in this loop would ignore cancellation
// without the select?
//
// Done when: Poll returns nil as soon as ready reports true, checking once per
// interval, and stops checking and returns ctx.Err() once ctx is done.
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
