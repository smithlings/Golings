//go:build mutant2

package writeaproperty

import (
	"fmt"
	"unicode/utf8"
)

// Mutant: the last part can be one byte too long.
// Split cuts text into parts of at most limit bytes. A valid text gives valid parts.
func Split(text string, limit int) ([]string, error) {
	if limit < utf8.UTFMax {
		return nil, fmt.Errorf("limit %d: a character can have %d bytes", limit, utf8.UTFMax)
	}
	var parts []string
	for len(text) > limit+1 {
		cut := 0
		for {
			_, size := utf8.DecodeRuneInString(text[cut:]) // 1 for a byte that is not valid
			if cut+size > limit {
				break
			}
			cut += size
		}
		parts = append(parts, text[:cut])
		text = text[cut:]
	}
	if text != "" {
		parts = append(parts, text)
	}
	return parts, nil
}
