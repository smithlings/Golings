// I AM NOT DONE

// Every exported name is a promise. Once another module calls it, you
// cannot rename it, change its signature or delete it without breaking
// that module. A name that starts with a lower-case letter is private to
// its package, and you can change it whenever you like. `go doc -all .`
// lists what you have promised.
//
// TODO:
//  1. The package promises only what its callers need, which is Make.
//  2. Make behaves exactly as before.
//
// Ask yourself: Which exported name would you regret if it stayed in the API
// forever?
package slug

import (
	"strings"
	"unicode"
)

// Separator joins the words of a slug.
const Separator = "-"

// Make turns a title into a URL slug: "Go 1.27 Released!" becomes
// "go-1-27-released".
func Make(title string) string {
	return TrimSeparators(CollapseSeparators(Fold(title)))
}

// Fold lowercases s and replaces every rune that is not a letter or a
// digit with Separator.
func Fold(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return '-'
	}, s)
}

// CollapseSeparators replaces runs of Separator with one.
func CollapseSeparators(s string) string {
	for strings.Contains(s, Separator+Separator) {
		s = strings.ReplaceAll(s, Separator+Separator, Separator)
	}
	return s
}

// TrimSeparators removes Separator from both ends of s.
func TrimSeparators(s string) string {
	return strings.Trim(s, Separator)
}
