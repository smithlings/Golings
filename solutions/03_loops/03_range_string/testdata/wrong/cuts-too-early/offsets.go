// Wrong: the loop stops at limit, and a character that just fits is lost.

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
	end := 0
	for i := range s {
		if i >= limit {
			break
		}
		end = i
	}
	return s[:end]
}
