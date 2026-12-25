// Package utils has helper functions.
package utils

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

// Slugify lower-cases title and joins its words with hyphens.
func Slugify(title string) string {
	return strings.Join(Words(strings.ToLower(title)), "-")
}

const wordsPerMinute = 200

// ReadingTime returns a reading time such as "1 min read", rounding up.
func ReadingTime(text string) string {
	words := len(Words(text))
	minutes := max(1, (words+wordsPerMinute-1)/wordsPerMinute)
	return fmt.Sprintf("%d min read", minutes)
}
