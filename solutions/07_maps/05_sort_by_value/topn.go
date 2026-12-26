// You cannot sort a map, but you can sort a slice taken from it.
// slices.SortFunc orders a slice by any comparison you give it: a function
// of two elements that returns negative, zero or positive, like cmp.Compare.
// maps.Keys(m) gives the keys as an iterator, which is something that a loop can range
// over. slices.Collect turns an iterator into a slice.
//
// Ask yourself: Where does the sort find a word's count, and what decides
// the order of two words with the same count?
//
// Done when: TopN returns the n most frequent words, highest count first and
// equal counts in alphabetical order, or every word when there are fewer
// than n, and an empty list when n is zero or negative.
package topn

import (
	"cmp"
	"maps"
	"slices"
)

// TopN returns the n words with the highest counts.
func TopN(counts map[string]int, n int) []string {
	words := slices.Collect(maps.Keys(counts))
	slices.SortFunc(words, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(counts[b], counts[a]),
			cmp.Compare(a, b),
		)
	})
	return words[:max(0, min(n, len(words)))]
}
