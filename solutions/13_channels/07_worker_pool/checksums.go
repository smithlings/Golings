// In a worker pool, a fixed number of goroutines read jobs from one channel
// and write results to another. A `for v := range ch` loop ends only when
// ch is closed, and a channel may be closed only once nothing will send on
// it again. Here two loops wait for that: the workers' on jobs, and the
// collector's on results.
//
// "all goroutines in bubble are blocked" means that every goroutine of the test
// waits for another one, so none can go on. The output has a paragraph for each:
// "goroutine 19 [chan receive ...]" says what it waits for, and the first line
// with checksums.go below it says where. Skip the paragraphs without checksums.go.
//
// Ask yourself: Who must be finished before results is closed, and who tells
// the collector?
//
// Done when: Checksums returns the checksum of every path, computed by the
// given number of workers, and returns instead of blocking.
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
		defer close(jobs)
		for _, path := range paths {
			jobs <- path
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	sums := make(map[string]uint32, len(paths))
	for r := range results {
		sums[r.path] = r.sum
	}
	return sums
}
