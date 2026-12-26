package dedupe

import "strings"

// UniqueTags drops repeated tags and keeps the first of each, in order.
// Tags are compared without case and without surrounding spaces, empty tags
// are dropped, and the kept tag is trimmed.
func UniqueTags(tags []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, t := range tags {
		t = strings.TrimSpace(t)
		key := strings.ToLower(t)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, t)
	}
	return out
}

// UniqueIDs drops repeated group IDs and keeps the first of each, in order.
func UniqueIDs(ids []int) []int {
	seen := make(map[int]bool)
	var out []int
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	return out
}
