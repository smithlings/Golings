// Map iteration order is unspecified, and Go randomises it so that programs
// cannot come to depend on it. Output built by ranging over a map changes
// from run to run, which breaks tests, diffs and caches.
//
// Run the test a few times and watch the output order change.
//
// If the output must be stable, the order has to come from you, not from
// the map.
//
// Done when: Report lists the keys in alphabetical order, the same on every
// run.
package report

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Report renders counts as "key=value" lines. The strings.Builder collects them:
// Fprintf writes into it, and String returns the whole text.
func Report(counts map[string]int) string {
	var b strings.Builder
	for _, key := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(&b, "%s=%d\n", key, counts[key])
	}
	return b.String()
}
