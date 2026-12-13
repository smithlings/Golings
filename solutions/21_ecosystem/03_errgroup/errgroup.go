// golang.org/x/sync/errgroup runs a group of goroutines that can fail. It
// is sync.WaitGroup plus three things you would otherwise write by hand:
// Wait returns the first error, WithContext cancels the shared context as
// soon as one goroutine fails, and SetLimit caps how many run at once.
//
//	g, ctx := errgroup.WithContext(ctx)
//	g.SetLimit(4)
//	for i, path := range paths {
//		g.Go(func() error {
//			sums[i], err = checksum(ctx, path) // each goroutine writes its own index
//			return err
//		})
//	}
//	err := g.Wait()
//
// Writing to separate indexes of a slice needs no mutex. Pass the ctx from
// WithContext into the work, so the others stop when one fails. Plain
// sync.WaitGroup is enough when nothing can fail.
//
// TODO:
//  1. Run the exercise: the fetches run one at a time.
//  2. Fetch concurrently with an errgroup, at most 3 at once, keeping each
//     result at its url's index.
//  3. On the first error, cancel the rest and return that error.
package errgroup

import (
	"context"

	"golang.org/x/sync/errgroup"
)

type FetchFunc func(ctx context.Context, url string) (int, error)

// FetchAll returns the size of every url's body, in the order of urls.
func FetchAll(ctx context.Context, urls []string, fetch FetchFunc) ([]int, error) {
	sizes := make([]int, len(urls))
	g, ctx := errgroup.WithContext(ctx)
	g.SetLimit(3)
	for i, url := range urls {
		g.Go(func() error {
			size, err := fetch(ctx, url)
			sizes[i] = size
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return sizes, nil
}
