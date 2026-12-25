// Wrong: slug.Slugify and readtime.ReadTime: the names of the old package moved along, and each call says everything twice.

// Package slug turns titles into URL path segments.
package slug

import (
	"strings"
	"unicode"
)

// Slugify lower-cases title and joins its words with hyphens.
func Slugify(title string) string {
	return strings.Join(Words(strings.ToLower(title)), "-")
}

// Words returns the words of text. Everything that is not a letter or a digit
// separates them and is dropped.
func Words(text string) []string {
	return strings.FieldsFunc(text, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
