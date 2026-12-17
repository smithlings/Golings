// I AM NOT DONE

// Calls to different services do not depend on each other, so you can make
// them at the same time: start one goroutine per URL and wait for all of
// them. The whole batch then takes as long as the slowest call.
//
// Each goroutine writes its own slot of a slice made up front, so no two
// goroutines touch the same memory and the results stay in input order.
// sync.WaitGroup.Go starts a goroutine and tracks it, and Wait blocks until
// all of them have returned.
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
	for i, url := range urls {
		results[i] = check(ctx, client, url)
	}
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
