// I AM NOT DONE

// golang.org/x/sync/errgroup runs a group of goroutines that can fail. It
// is sync.WaitGroup plus three things you would otherwise write by hand:
// Wait returns the first error, WithContext cancels the shared context as
// soon as one goroutine fails, and SetLimit caps how many run at once.
// Go takes a func() error instead of a func().
//
// Writing to separate indexes of a slice needs no mutex. The cancellation
// only helps work that is given the group's context. Plain
// sync.WaitGroup is enough when nothing can fail.
//
// Ask yourself: What happens to the goroutines still running after the first
// error?
//
// Done when: FetchAll returns each size at its url's index with exactly 3
// fetches running at once, and on the first failure returns that error
// promptly, with the other fetches cancelled.
package errgroup

import "context"

type FetchFunc func(ctx context.Context, url string) (int, error)

// FetchAll returns the size of every url's body, in the order of urls.
func FetchAll(ctx context.Context, urls []string, fetch FetchFunc) ([]int, error) {
	sizes := make([]int, len(urls))
	for i, url := range urls {
		size, err := fetch(ctx, url)
		if err != nil {
			return nil, err
		}
		sizes[i] = size
	}
	return sizes, nil
}
