// Ranging over a string decodes UTF-8 for you. Each step gives the byte
// offset where a character starts, and the character as a rune:
//
//	for i, r := range "né" {
//		fmt.Println(i, string(r)) // 0 n, then 1 é
//	}
//
// An index loop (`for i := 0; i < len(s); i++`) does not decode. s[i] is
// one byte, and rune(s[i]) of the first byte of 'é' is not 'é'. The
// offsets range gives you are byte offsets too, so they jump by two after
// an 'é'. len(s) counts bytes as well, not characters.
//
// TODO:
//  1. Run the exercise: plain ASCII works, accented letters do not.
//  2. Rewrite Offsets so it returns the byte offset of every occurrence
//     of target, accented or not.
//  3. Fix Cut. It may cut only where a character starts. Which loop tells
//     you where that is?
//
// Done when:
//
//   - Offsets returns the byte offset where each occurrence of target starts,
//     and nil when target does not occur.
//   - Cut returns the longest beginning of s that has at most limit bytes and
//     ends between two characters. A string that fits comes back whole.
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
		if i > limit {
			break
		}
		end = i
	}
	return s[:end]
}
