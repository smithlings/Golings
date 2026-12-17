// Package slug turns titles into URL path segments.
package slug

import (
	"strings"
	"unicode"
)

// Make turns title into a lowercase slug.
func Make(title string) string {
	return MakeMax(title, 0)
}

// MakeMax is like Make, but returns at most max bytes, cut at a word
// boundary. A max of 0 means no limit.
func MakeMax(title string, max int) string {
	words := strings.FieldsFunc(strings.ToLower(title), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	s := strings.Join(words, "-")
	if max <= 0 || len(s) <= max {
		return s
	}
	if i := strings.LastIndexByte(s[:max+1], '-'); i > 0 {
		return s[:i]
	}
	return s[:max]
}
