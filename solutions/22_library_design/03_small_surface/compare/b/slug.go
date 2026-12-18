package slug

import (
	"strings"
	"unicode"
)

// Make turns a title into a URL slug: "Go 1.27 Released!" becomes
// "go-1-27-released". Letters and digits are kept and lowercased. Every run
// of anything else becomes one "-", and there is none at either end.
func Make(title string) string {
	var b strings.Builder
	gap := false
	for _, r := range title {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			gap = true
			continue
		}
		if gap && b.Len() > 0 {
			b.WriteByte('-')
		}
		gap = false
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
