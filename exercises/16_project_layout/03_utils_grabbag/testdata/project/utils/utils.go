// Package utils has helper functions.
package utils

import (
	"fmt"
	"strings"
	"unicode"
)

const wordsPerMinute = 200

// Slugify lower-cases title and joins its words with hyphens, dropping
// everything that is not a letter or a digit.
func Slugify(title string) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	return strings.Join(words, "-")
}

// ReadingTime returns a reading time such as "1 min read", rounding up.
func ReadingTime(text string) string {
	words := len(strings.Fields(text))
	minutes := max(1, (words+wordsPerMinute-1)/wordsPerMinute)
	return fmt.Sprintf("%d min read", minutes)
}
