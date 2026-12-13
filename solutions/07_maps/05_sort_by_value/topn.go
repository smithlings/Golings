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
// TODO: implement TopN so it returns the n most frequent words:
//  1. highest count first
//  2. equal counts in alphabetical order
//  3. fewer than n words means return them all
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
	return words[:min(n, len(words))]
}
