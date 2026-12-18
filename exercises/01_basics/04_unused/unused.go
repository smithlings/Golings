// I AM NOT DONE

// Go refuses to compile an unused local variable or an unused import. Other
// languages warn about these. In Go they are compile errors, because an
// unused variable is often a value someone forgot to check.
//
// The blank identifier _ is a name that discards whatever is assigned to
// it. It can stand in for any value you do not need, in any position of a
// multi-value assignment or range clause.
//
// TODO:
//  1. Run the exercise and read the compiler errors.
//  2. Fix them without adding code that pretends to use the values.
//
// Done when: the package compiles and FirstWord returns the first
// space-separated word of a line, or "" for an empty line.
package unused

import (
	"os"
	"strings"
)

// FirstWord returns the first space-separated word of line, or "".
func FirstWord(line string) string {
	word, rest, found := strings.Cut(line, " ")
	debug := true
	return word
}
