// I AM NOT DONE

// Code that takes a context.Context needs one in its tests. Since Go 1.24
// the testing package can hand a test a context that is cancelled just
// before the test's Cleanup functions run. Anything you start with it is
// told to stop when the test ends, and a Cleanup can wait until it has
// stopped.
//
// context.Background() is never cancelled, so a goroutine started with it
// outlives the test and keeps running into the next one.
//
// check_test.go runs TestWorkerHandlesJobs against two broken copies of Start,
// one that hands over the wrong job and one that ignores its context. The test must fail
// on both.
//
// Ask yourself: Why must the Cleanup wait for the poller, not just cancel it?
//
// Done when: TestWorkerHandlesJobs in worker_test.go passes, and the worker it
// starts with Start has stopped by the time the test's Cleanup runs.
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
