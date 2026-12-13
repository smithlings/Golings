// Mixed: goroutines, a mutex or per-goroutine results, maps, structs and
// sorting with slices.SortFunc.
//
// TopWords loads every document concurrently (each load is a slow network
// fetch), counts the words across all of them, and returns the n most
// frequent. Split words with strings.Fields and lowercase them with
// strings.ToLower. Sort by count, highest first, and break ties
// alphabetically so the result is stable:
//
//	slices.SortFunc(xs, func(a, b T) int {
//		return cmp.Or(cmp.Compare(b.Count, a.Count), strings.Compare(a.Word, b.Word))
//	})
//
// TODO:
//  1. Call every loader in its own goroutine (the test can tell if you
//     don't) and wait for all of them.
//  2. Count words without a data race. Either lock a shared map, or give
//     each goroutine its own map and merge them after Wait.
//  3. Return at most n WordCounts, sorted as described.
package topwords

import (
	"cmp"
	"maps"
	"slices"
	"strings"
	"sync"
)

type WordCount struct {
	Word  string
	Count int
}

// TopWords returns the n most frequent words across every loaded document.
func TopWords(loaders []func() string, n int) []WordCount {
	var (
		mu     sync.Mutex
		counts = make(map[string]int)
		wg     sync.WaitGroup
	)
	for _, load := range loaders {
		wg.Go(func() {
			words := strings.Fields(load())
			mu.Lock()
			defer mu.Unlock()
			for _, word := range words {
				counts[strings.ToLower(word)]++
			}
		})
	}
	wg.Wait()

	top := make([]WordCount, 0, len(counts))
	for _, word := range slices.Sorted(maps.Keys(counts)) {
		top = append(top, WordCount{word, counts[word]})
	}
	slices.SortStableFunc(top, func(a, b WordCount) int {
		return cmp.Compare(b.Count, a.Count)
	})
	return top[:min(n, len(top))]
}
