// I AM NOT DONE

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
//
// Ask yourself: Which parts of this code wait on the network, and which only
// compute?
package topwords

type WordCount struct {
	Word  string
	Count int
}

// TopWords returns the n most frequent words across every loaded document.
func TopWords(loaders []func() string, n int) []WordCount {
	return nil
}
