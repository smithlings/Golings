// Package slug turns titles into URL path segments.
package slug

import (
	"strings"
	"unicode"
)

// Make lower-cases title and joins its words with hyphens, dropping
// everything that is not a letter or a digit.
func Make(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "-")
}
