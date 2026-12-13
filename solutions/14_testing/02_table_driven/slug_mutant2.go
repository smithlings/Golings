//go:build mutant2

package slug

import (
	"strings"
	"unicode"
)

// Mutant: one dash per separator character, so "a, b" becomes "a--b".
func Slugify(title string) string {
	mapped := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return '-'
	}, strings.ToLower(title))
	return strings.Trim(mapped, "-")
}
