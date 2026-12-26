package dedupe

import "strings"

// uniqueBy drops values whose key was already seen and keeps the first of
// each, in order.
func uniqueBy[T any, K comparable](xs []T, key func(T) K) []T {
	seen := make(map[K]bool)
	var out []T
	for _, x := range xs {
		k := key(x)
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, x)
	}
	return out
}

// UniqueTags drops repeated tags and keeps the first of each, in order.
// Tags are compared without case and without surrounding spaces, empty tags
// are dropped, and the kept tag is trimmed.
func UniqueTags(tags []string) []string {
	var cleaned []string
	for _, t := range tags {
		if t = strings.TrimSpace(t); t != "" {
			cleaned = append(cleaned, t)
		}
	}
	return uniqueBy(cleaned, strings.ToLower)
}

// UniqueIDs drops repeated group IDs and keeps the first of each, in order.
func UniqueIDs(ids []int) []int {
	return uniqueBy(ids, func(id int) int { return id })
}
