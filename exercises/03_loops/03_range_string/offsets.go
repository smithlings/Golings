// I AM NOT DONE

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
// an 'é'.
//
// TODO:
//  1. Run the exercise: plain ASCII works, accented letters do not.
//  2. Rewrite Offsets so it returns the byte offset of every occurrence
//     of target, accented or not.
//
// Done when: Offsets returns the byte offset where each occurrence of
// target starts, multi-byte characters included, and nil when target does
// not occur.
package offsets

// Offsets returns the byte offset of every occurrence of target in s,
// suitable for slicing s.
func Offsets(s string, target rune) []int {
	var found []int
	for i := 0; i < len(s); i++ {
		if rune(s[i]) == target {
			found = append(found, i)
		}
	}
	return found
}
