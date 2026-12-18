package slug

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// maxLen is the size of the slug column, in bytes.
const maxLen = 30

// Make turns a title into a URL slug: "Go 1.27 Released!" becomes
// "go-1-27-released". Letters and digits are kept and lowercased. Every run
// of anything else becomes one "-", and there is none at either end. A slug
// is at most maxLen bytes and never ends in the middle of a character.
func Make(title string) string {
	var b strings.Builder
	gap := false
	for _, r := range title {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			gap = true
			continue
		}
		r = unicode.ToLower(r)
		need := utf8.RuneLen(r)
		if gap && b.Len() > 0 {
			need++
		}
		if b.Len()+need > maxLen {
			break
		}
		if gap && b.Len() > 0 {
			b.WriteByte('-')
		}
		gap = false
		b.WriteRune(r)
	}
	return b.String()
}
