// Wrong: utils moved to slug as it was, and readtime is an empty package.

// Package slug turns titles into URL path segments.
package slug

import (
	"fmt"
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

// Make lower-cases title and joins its words with hyphens.
func Make(title string) string {
	return strings.Join(Words(strings.ToLower(title)), "-")
}

const wordsPerMinute = 200

// Estimate returns a reading time such as "1 min read", rounding up.
func Estimate(text string) string {
	words := len(Words(text))
	minutes := max(1, (words+wordsPerMinute-1)/wordsPerMinute)
	return fmt.Sprintf("%d min read", minutes)
}
