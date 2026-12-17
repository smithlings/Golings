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
// Ask yourself: Which parts of this code wait on the network, and which only
// compute?
//
// Done when: TopWords runs the loaders at the same time, counts the lowercased
// words of all documents without a race, and returns at most n WordCount
// values, highest count first, ties in alphabetical order.
package topwords

type WordCount struct {
	Word  string
	Count int
}

// TopWords returns the n most frequent words across every loaded document.
func TopWords(loaders []func() string, n int) []WordCount {
	return nil
}
