package slug

import (
	"strings"
	"unicode"
)

const separator = "-"

// Make turns a title into a URL slug: "Go 1.27 Released!" becomes
// "go-1-27-released". Letters and digits are kept and lowercased. Every run
// of anything else becomes one "-", and there is none at either end.
func Make(title string) string {
	return trimSeparators(collapseSeparators(fold(title)))
}

// fold lowercases s and replaces every rune that is not a letter or a
// digit with separator.
func fold(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return '-'
	}, s)
}

func collapseSeparators(s string) string {
	for strings.Contains(s, separator+separator) {
		s = strings.ReplaceAll(s, separator+separator, separator)
	}
	return s
}

func trimSeparators(s string) string {
	return strings.Trim(s, separator)
}
