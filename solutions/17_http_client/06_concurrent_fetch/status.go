// Calls to different services do not depend on each other, so they can be
// in flight at the same time. The whole batch then takes as long as the
// slowest call instead of the sum of all of them.
//
// Goroutines that write to different slots of a slice made up front touch
// different memory, so they need no lock and the results keep their
// order. Chapter 12 showed how to wait until all of them have returned.
//
// Ask yourself: How long does the batch take if one call is much slower than
// the rest?
//
// Done when: CheckAll returns one Result per URL, in input order, with each
// status code, and five calls of 300ms take well under a second in total.
package status

import (
	"context"
	"net/http"
	"sync"
)

// Result is the outcome of one health check.
type Result struct {
	URL    string
	Status int
	Err    error
}

// CheckAll requests every URL and reports each status code.
func CheckAll(ctx context.Context, client *http.Client, urls []string) []Result {
	results := make([]Result, len(urls))
	var wg sync.WaitGroup
	for i, url := range urls {
		wg.Go(func() {
			results[i] = check(ctx, client, url)
		})
	}
	wg.Wait()
	return results
}

func check(ctx context.Context, client *http.Client, url string) Result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	resp.Body.Close()
	return Result{URL: url, Status: resp.StatusCode}
}
