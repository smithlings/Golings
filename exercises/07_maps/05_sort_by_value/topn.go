// I AM NOT DONE

// You cannot sort a map, but you can sort a slice taken from it. To order
// by something other than the natural order, give slices.SortFunc a
// comparison that returns negative, zero or positive:
//
//	slices.SortFunc(names, func(a, b string) int {
//		return cmp.Or(cmp.Compare(len(a), len(b)), strings.Compare(a, b))
//	})
//
// cmp.Or returns the first non-zero result, which chains tie-breakers (see
// 05_slices/06_sort_func). slices.Collect turns an iterator into a slice.
//
// Done when: TopN returns the n most frequent words, highest count first and
// equal counts in alphabetical order, or every word when there are fewer
// than n.
package topn

// TopN returns the n words with the highest counts.
func TopN(counts map[string]int, n int) []string {
	return nil
}
