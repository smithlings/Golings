package slug

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const separator = "-"

// maxLen is the size of the slug column, in bytes.
const maxLen = 30

// Make turns a title into a URL slug: "Go 1.27 Released!" becomes
// "go-1-27-released". Letters and digits are kept and lowercased. Every run
// of anything else becomes one "-", and there is none at either end. A slug
// is at most maxLen bytes and never ends in the middle of a character.
func Make(title string) string {
	return limit(trimSeparators(collapseSeparators(fold(title))), maxLen)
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

// limit cuts s to at most n bytes, after the last whole rune that fits,
// and drops a separator left at the end.
func limit(s string, n int) string {
	if len(s) <= n {
		return s
	}
	end := 0
	for i, r := range s {
		if i+utf8.RuneLen(r) > n {
			break
		}
		end = i + utf8.RuneLen(r)
	}
	return strings.TrimSuffix(s[:end], separator)
}
