//go:build mutant1

package slug

import (
	"strings"
	"unicode"
)

// Mutant: forgets to lowercase.
func Slugify(title string) string {
	words := strings.FieldsFunc(title, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "-")
}
