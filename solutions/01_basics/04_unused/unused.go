// Go refuses to compile an unused local variable or an unused import. Other
// languages warn about these. In Go they are compile errors, because an
// unused variable is often a value someone forgot to check.
//
// When a function returns a value you do not need, assign it to the blank
// identifier _ :
//
//	_, err := strconv.Atoi(s) // keep the error, drop the number
//
// TODO:
//  1. Run the exercise and read the compiler errors.
//  2. Fix them without adding code that pretends to use the values:
//     remove what is not needed, use _ where a value must be received.
package unused

import "strings"

// FirstWord returns the first space-separated word of line, or "".
func FirstWord(line string) string {
	word, _, _ := strings.Cut(line, " ")
	return word
}
