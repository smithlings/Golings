// Wrong: limit is a number of bytes, not of characters.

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
	r := []rune(s)
	return string(r[:min(limit, len(r))])
}
