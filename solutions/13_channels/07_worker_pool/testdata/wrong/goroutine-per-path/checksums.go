// Wrong: starts one goroutine for each path, however few workers were asked for.

package workerpool

import "sync"

// Checksums computes sum(path) for every path.
func Checksums(paths []string, workers int, sum func(path string) uint32) map[string]uint32 {
	var mu sync.Mutex
	var wg sync.WaitGroup
	sums := make(map[string]uint32, len(paths))
	for _, path := range paths {
		wg.Go(func() {
			s := sum(path)
			mu.Lock()
			defer mu.Unlock()
			sums[path] = s
		})
	}
	wg.Wait()
	return sums
}
