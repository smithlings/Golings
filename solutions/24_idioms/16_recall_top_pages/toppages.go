// A weekly report lists the most visited pages of a site. Rank sorts the
// page counts in place so the busiest page comes first. Pages with the same
// number of views must come out in alphabetical order by path, so that two
// runs over the same data give the same report and diffs between weeks stay
// small. The report keeps changing order between runs. An idea from an
// earlier chapter is wrong in this code.
//
// Done when: Rank orders a []Page by Views, highest first, and puts pages
// with equal Views in ascending Path order.
package toppages

import (
	"cmp"
	"slices"
)

// Page is one row of the report.
type Page struct {
	Path  string
	Views int
}

// Rank sorts pages in place for the report.
func Rank(pages []Page) {
	slices.SortFunc(pages, func(a, b Page) int {
		return cmp.Or(
			cmp.Compare(b.Views, a.Views),
			cmp.Compare(a.Path, b.Path),
		)
	})
}
