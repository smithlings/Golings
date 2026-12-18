// I AM NOT DONE

// Collecting results from goroutines with append is a common mistake.
// append reads and writes the slice header, so concurrent appends race,
// lose values, and come back in whatever order the goroutines finished.
//
// Think about which parts of a slice two goroutines would both touch, and
// whether they have to.
//
// Ask yourself: What does append read and write that every goroutine shares?
//
// Done when: Sizes still fetches the sizes concurrently, without a race, and
// sizes[i] is the size of files[i].
package resultsbyindex

import "sync"

// Sizes measures every file concurrently. sizes[i] is the size of files[i].
func Sizes(files []string, measure func(path string) int64) []int64 {
	var sizes []int64
	var wg sync.WaitGroup
	for _, file := range files {
		wg.Go(func() {
			sizes = append(sizes, measure(file))
		})
	}
	wg.Wait()
	return sizes
}
