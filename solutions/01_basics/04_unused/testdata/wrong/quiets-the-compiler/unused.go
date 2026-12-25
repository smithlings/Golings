// Wrong: everything unused is still there, assigned to _ so that it compiles.

package unused

import (
	"os"
	"strings"
)

var _ = os.Args

// FirstWord returns the first space-separated word of line, or "".
func FirstWord(line string) string {
	word, rest, found := strings.Cut(line, " ")
	debug := true
	_, _ = rest, found
	_ = debug
	return word
}
