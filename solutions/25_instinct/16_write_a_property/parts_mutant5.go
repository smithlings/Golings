//go:build mutant5

package writeaproperty

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Mutant: cuts at the last space, and the part before it can be short.
// Split cuts text into parts of at most limit bytes. A valid text gives valid parts.
func Split(text string, limit int) ([]string, error) {
	if limit < utf8.UTFMax {
		return nil, fmt.Errorf("limit %d: a character can have %d bytes", limit, utf8.UTFMax)
	}
	var parts []string
	for len(text) > limit {
		cut := 0
		for {
			_, size := utf8.DecodeRuneInString(text[cut:]) // 1 for a byte that is not valid
			if cut+size > limit {
				break
			}
			cut += size
		}
		if space := strings.LastIndex(text[:cut], " "); space > 0 {
			cut = space
		}
		parts = append(parts, text[:cut])
		text = text[cut:]
	}
	if text != "" {
		parts = append(parts, text)
	}
	return parts, nil
}
