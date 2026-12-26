// I AM NOT DONE

// Go refuses to compile an unused local variable or an unused import. Other
// languages warn about these. In Go they are compile errors, because an
// unused variable is often a value someone forgot to check.
//
// The blank identifier _ is a name that discards whatever is assigned to
// it. It can stand in for any value you do not need, in any position of a
// multi-value assignment or in a loop.
//
// strings.Cut splits a text at the first separator. It returns the part before it, the part
// after it, and whether the separator was there.
//
// TODO:
//  1. Run the exercise and read the compiler errors.
//  2. Fix them without adding code that pretends to use the values.
//
// Done when: the package compiles and FirstWord returns the first
// space-separated word of a line, or "" for an empty line, with no statement
// that only quiets the compiler.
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
