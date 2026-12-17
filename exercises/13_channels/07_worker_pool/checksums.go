// I AM NOT DONE

// In a worker pool, a fixed number of goroutines read jobs from one channel
// and write results to another. Two closes make it terminate. First, the
// producer closes jobs after the last send, so each worker's
// `for job := range jobs` ends. Second, something closes results once every
// worker has returned, so the collector's `for r := range results` ends.
// That is only safe after wg.Wait(), and it must not block the collector,
// so it runs in its own goroutine:
//
//	go func() {
//		wg.Wait()
//		close(results)
//	}()
//
// TODO:
//  1. Run the exercise: everything blocks.
//  2. Add the two closes so the pool shuts down once all jobs are done.
//
// Ask yourself: Who must be finished before results is closed, and who tells
// the collector?
package workerpool

import "sync"

type result struct {
	path string
	sum  uint32
}

// Checksums computes sum(path) for every path using a fixed pool of workers.
func Checksums(paths []string, workers int, sum func(path string) uint32) map[string]uint32 {
	jobs := make(chan string)
	results := make(chan result)

	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for path := range jobs {
				results <- result{path, sum(path)}
			}
		})
	}

	go func() {
		for _, path := range paths {
			jobs <- path
		}
	}()

	go func() {
		wg.Wait()
	}()

	sums := make(map[string]uint32, len(paths))
	for r := range results {
		sums[r.path] = r.sum
	}
	return sums
}
