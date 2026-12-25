// Wrong: half a character is still two bytes of rubbish, now as U+FFFD.

package offsets

// Offsets returns the byte offset of every occurrence of target in s,
// suitable for slicing s.
func Offsets(s string, target rune) []int {
	var found []int
	for i, r := range s {
		if r == target {
			found = append(found, i)
		}
	}
	return found
}

// Cut shortens s to at most limit bytes, for a database column of that size.
func Cut(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	return string([]rune(s[:limit]))
}
