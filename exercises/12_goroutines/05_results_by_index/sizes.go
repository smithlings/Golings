// I AM NOT DONE

// Collecting results from goroutines with append is a common mistake.
// append reads and writes the slice header, so concurrent appends race,
// lose values, and come back in whatever order the goroutines finished.
//
// When you know how many results there will be, you need no lock.
// Different elements of a slice are different variables, so goroutines
// that never write the same element do not race with each other.
//
// Ask yourself: Why does writing scores[i] need no lock when append does?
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
