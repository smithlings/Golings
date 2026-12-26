// A signup form sends a list of tag names and a list of numeric group IDs.
// Both lists are cleaned the same way: a repeated entry is dropped and the
// first one stays, in the order it came. The IDs are not cleaned yet.
//
// Done when: UniqueTags and UniqueIDs drop repeated entries and keep the
// first of each, in order.
package dedupe

// UniqueTags drops repeated tags and keeps the first of each, in order.
func UniqueTags(tags []string) []string {
	seen := make(map[string]bool)
	var out []string
	for _, t := range tags {
		if seen[t] {
			continue
		}
		seen[t] = true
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
