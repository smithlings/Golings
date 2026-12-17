// I AM NOT DONE

// Collecting results from goroutines with append is a common mistake.
// append reads and writes the slice header, so concurrent appends race,
// lose values, and come back in whatever order the goroutines finished.
//
// When you know how many results there will be, you need no lock. Make the
// slice up front and let each goroutine write only its own index, because
// different elements of a slice are different variables.
//
//	scores := make([]int, len(players))
//	for i, player := range players {
//		wg.Go(func() { scores[i] = score(player) }) // i is per-iteration since Go 1.22
//	}
//
// TODO:
//  1. Run the exercise: the race detector flags the append.
//  2. Pre-size the result slice and write each size at its file's index,
//     so the output order matches the input order.
//
// Ask yourself: Why does writing scores[i] need no lock when append does?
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
