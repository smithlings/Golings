package dedupe

// unique drops repeated values and keeps the first of each, in order.
func unique[T comparable](xs []T) []T {
	seen := make(map[T]bool)
	var out []T
	for _, x := range xs {
		if seen[x] {
			continue
		}
		seen[x] = true
		out = append(out, x)
	}
	return out
}

// UniqueTags drops repeated tags and keeps the first of each, in order.
func UniqueTags(tags []string) []string { return unique(tags) }

// UniqueIDs drops repeated group IDs and keeps the first of each, in order.
func UniqueIDs(ids []int) []int { return unique(ids) }
