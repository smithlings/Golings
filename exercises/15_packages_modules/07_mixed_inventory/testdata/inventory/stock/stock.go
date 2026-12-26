// Package stock counts and reports warehouse items.
package stock

// count returns how many times each item appears.
func count(items []string) map[string]int {
	counts := make(map[string]int)
	for _, item := range items {
		counts[item]++
	}
	return counts
}

// Report renders one "item count" line per item, sorted by item name.
func Report(counts map[string]int) string {
	return ""
}
