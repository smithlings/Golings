// I AM NOT DONE

// Code that takes a context.Context needs one in its tests. Since Go 1.24,
// t.Context() returns a context that is cancelled just before the test's
// Cleanup functions run. Anything you start with it is told to stop when
// the test ends, and a Cleanup can wait until it has stopped.
//
// context.Background() is never cancelled, so a goroutine started with it
// outlives the test and keeps running into the next one.
//
//	func TestPoller(t *testing.T) {
//		done := StartPoller(t.Context())
//		t.Cleanup(func() { <-done }) // ctx is already cancelled here
//	}
//
// TODO (edit worker_test.go):
//  1. Run the exercise: the Cleanup reports the worker never stopped.
//  2. Start the worker with the test's own context instead.
//
// Ask yourself: Why must the Cleanup wait for the poller, not just cancel it?
package worker

import "context"

// Start handles jobs until ctx is cancelled. The returned channel is closed
// when the worker has stopped.
func Start(ctx context.Context, jobs <-chan string, handle func(job string)) <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case <-ctx.Done():
				return
			case job := <-jobs:
				handle(job)
			}
		}
	}()
	return done
}
