// Sound: Words has a package of its own, and the two others know nothing of each other.

// Package text cuts texts into pieces.
package text

import (
	"strings"
	"unicode"
)

// Words returns the words of text. Everything that is not a letter or a digit
// separates them and is dropped.
func Words(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
