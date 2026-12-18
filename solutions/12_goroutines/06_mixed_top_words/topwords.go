// Mixed: goroutines, a mutex or per-goroutine results, maps, structs and
// sorting with slices.SortFunc.
//
// TopWords loads every document concurrently (each load is a slow network
// fetch), counts the words across all of them, and returns the n most
// frequent. Split words with strings.Fields and lowercase them with
// strings.ToLower. Sort by count, highest first, and break ties
// alphabetically so the result is stable.
//
// Ask yourself: Which parts of this code wait on the network, and which only
// compute?
//
// Done when: TopWords runs the loaders at the same time, counts the lowercased
// words of all documents without a race, and returns at most n WordCount
// values, highest count first, ties in alphabetical order.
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
