// I AM NOT DONE

// Map iteration order is unspecified, and Go randomises it so that programs
// cannot come to depend on it. Output built by ranging over a map changes
// from run to run, which breaks tests, diffs and caches.
//
// Run the test a few times and watch the output order change.
//
// Since Go 1.23 the maps package returns iterators over a map's keys or
// values, and slices.Sorted collects any iterator into a sorted slice.
//
// Done when: Report lists the keys in alphabetical order, the same on every
// run.
package report

import (
	"fmt"
	"strings"
)

// Report renders counts as "key=value" lines.
func Report(counts map[string]int) string {
	var b strings.Builder
	for key, n := range counts {
		fmt.Fprintf(&b, "%s=%d\n", key, n)
	}
	return b.String()
}
