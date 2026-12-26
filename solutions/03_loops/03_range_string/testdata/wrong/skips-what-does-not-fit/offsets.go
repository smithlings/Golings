// Wrong: leaves out the character that is too long, and goes on after it.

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
	var short string
	for _, r := range s {
		if len(short)+len(string(r)) <= limit {
			short += string(r)
		}
	}
	return short
}
