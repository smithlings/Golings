// Wrong: each package has its own copy of Words. When one of them is corrected, the other one stays as it was.

// Package readtime estimates how long a text takes to read.
package readtime

import (
	"fmt"
	"strings"
	"unicode"
)

const wordsPerMinute = 200

// Estimate returns a reading time such as "1 min read", rounding up.
func Estimate(text string) string {
	count := len(words(text))
	minutes := max(1, (count+wordsPerMinute-1)/wordsPerMinute)
	return fmt.Sprintf("%d min read", minutes)
}

// words returns the words of text. Everything that is not a letter or a digit
// separates them and is dropped.
func words(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
