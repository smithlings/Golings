//go:build !mutant1 && !mutant2 && !mutant3

package slug

import (
	"strings"
	"unicode"
)

// Slugify turns a title into a URL path segment: "Hello, World!" is
// "hello-world".
func Slugify(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "-")
}
