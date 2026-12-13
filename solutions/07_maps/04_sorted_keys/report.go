// Map iteration order is unspecified, and Go randomises it so that programs
// cannot come to depend on it. Output built by ranging over a map changes
// from run to run, which breaks tests, diffs and caches.
//
// For a stable order, sort the keys first. maps.Keys returns an iterator
// over the keys, and slices.Sorted collects an iterator into a sorted slice:
//
//	for _, name := range slices.Sorted(maps.Keys(m)) { ... }
//
// TODO:
//  1. Run the test a few times and watch the output order change.
//  2. Make Report list keys in alphabetical order.
package report

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Report renders counts as "key=value" lines.
func Report(counts map[string]int) string {
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(&b, "%s=%d\n", key, counts[key])
	}
	return b.String()
}
