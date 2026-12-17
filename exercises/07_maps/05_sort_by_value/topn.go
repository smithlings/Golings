// I AM NOT DONE

// You cannot sort a map, but you can sort its keys. To order by value, sort
// the keys with a comparison that looks the values up:
//
//	keys := slices.Collect(maps.Keys(scores))
//	slices.SortFunc(keys, func(a, b string) int {
//		return cmp.Compare(scores[a], scores[b])
//	})
//
// slices.Collect turns an iterator into a slice. cmp.Or chains tie-breakers
// (see 05_slices/06_sort_func).
//
// Done when: TopN returns the n most frequent words, highest count first and
// equal counts in alphabetical order, or every word when there are fewer
// than n.
package topn

// TopN returns the n words with the highest counts.
func TopN(counts map[string]int, n int) []string {
	return nil
}
