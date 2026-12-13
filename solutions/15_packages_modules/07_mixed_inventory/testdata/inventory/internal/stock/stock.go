// Package stock counts and reports warehouse items.
package stock

import (
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Count returns how many times each item appears.
func Count(items []string) map[string]int {
	counts := make(map[string]int)
	for _, item := range items {
		counts[item]++
	}
	return counts
}

// Report renders one "item count" line per item, sorted by item name.
func Report(counts map[string]int) string {
	var b strings.Builder
	for _, item := range slices.Sorted(maps.Keys(counts)) {
		fmt.Fprintf(&b, "%s %d\n", item, counts[item])
	}
	return b.String()
}
