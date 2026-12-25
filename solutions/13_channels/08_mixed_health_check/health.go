// Mixed: channels, context, goroutines, structs, errors and slices.
//
// CheckAll runs a health check against every service and reports each
// result in input order. Requirements:
//
//   - At most `limit` checks run at once.
//   - Each check gets its own context with a per-check timeout of
//     `timeout`, derived from ctx with context.WithTimeout(ctx, timeout). Call the
//     returned cancel function when the check is done.
//   - If ctx is already cancelled when a service's turn comes, do not call
//     check for it: record ctx.Err() as its error. Waiting for a free slot
//     must also give up when ctx is done.
//   - Result i belongs to services[i].
//
// Ask yourself: Which limit applies to waiting for a slot, and which applies to
// running a check?
//
// Done when: CheckAll returns one Result per service in input order, with the
// check's error or context.DeadlineExceeded after timeout, runs at most limit
// checks at once, and gives every service context.Canceled without calling
// check once ctx is cancelled.
package healthcheck

import (
	"context"
	"sync"
	"time"
)

type Result struct {
	Service string
	Err     error // nil means healthy
}

// CheckAll checks every service and returns one Result per service.
func CheckAll(ctx context.Context, services []string, limit int, timeout time.Duration,
	check func(ctx context.Context, service string) error) []Result {
	results := make([]Result, len(services))
	slots := make(chan struct{}, limit)
	var wg sync.WaitGroup
	for i, service := range services {
		results[i].Service = service
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			results[i].Err = ctx.Err()
			continue
		}
		if err := ctx.Err(); err != nil {
			<-slots
			results[i].Err = err
			continue
		}
		wg.Go(func() {
			defer func() { <-slots }()
			checkCtx, cancel := context.WithTimeout(ctx, timeout)
			defer cancel()
			results[i].Err = check(checkCtx, service)
		})
	}
	wg.Wait()
	return results
}
