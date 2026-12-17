// I AM NOT DONE

// slices.Sort sorts anything ordered (numbers, strings). For structs, use
// slices.SortFunc with a comparison that returns negative, zero or positive.
// cmp.Compare(a, b) builds that from two ordered values:
//
//	slices.SortFunc(words, func(a, b string) int {
//		return cmp.Compare(len(a), len(b)) // shortest first
//	})
//
// cmp.Or returns its first non-zero argument. Since Compare gives 0 for a
// tie, Or can chain tie-breakers: later comparisons only count when the
// earlier ones say equal. Swapping the two operands reverses a comparison.
//
// TODO:
//  1. Sort newest first: higher Major first, then higher Minor.
//  2. Break remaining ties by Name, A to Z.
//
// Done when: SortNewestFirst orders a []Release by Major descending, then
// Minor descending, then Name ascending.
package releases

import (
	"cmp"
	"slices"
)

type Release struct {
	Name         string
	Major, Minor int
}

func SortNewestFirst(rs []Release) {
	slices.SortFunc(rs, func(a, b Release) int {
		return cmp.Compare(a.Major, b.Major)
	})
}
