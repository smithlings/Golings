// I AM NOT DONE

// slices.Sort sorts anything ordered (numbers, strings). For structs, use
// slices.SortFunc with a comparison that returns negative, zero or positive.
// cmp.Compare(a, b) builds that from two ordered values, and cmp.Or returns
// its first non-zero argument, which chains tie-breakers:
//
//	slices.SortFunc(people, func(a, b Person) int {
//		return cmp.Or(
//			cmp.Compare(a.Last, b.Last),   // by last name,
//			cmp.Compare(a.First, b.First), // then first name
//		)
//	})
//
// Swap the arguments, cmp.Compare(b.X, a.X), to sort descending.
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
