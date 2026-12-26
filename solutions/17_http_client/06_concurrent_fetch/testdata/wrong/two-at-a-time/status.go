// Wrong: never has more than two requests in flight.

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
	slots := make(chan struct{}, 2)
	for i, url := range urls {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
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
