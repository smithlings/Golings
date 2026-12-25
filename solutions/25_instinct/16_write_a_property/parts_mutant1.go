//go:build mutant1

package writeaproperty

import (
	"fmt"
	"unicode/utf8"
)

// Mutant: writes ? for a byte that is not valid UTF-8.
// Split cuts text into parts of at most limit bytes. A valid text gives valid parts.
func Split(text string, limit int) ([]string, error) {
	if limit < utf8.UTFMax {
		return nil, fmt.Errorf("limit %d: a character can have %d bytes", limit, utf8.UTFMax)
	}
	text = withQuestionMarks(text)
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
		parts = append(parts, text[:cut])
		text = text[cut:]
	}
	if text != "" {
		parts = append(parts, text)
	}
	return parts, nil
}

func withQuestionMarks(text string) string {
	bytes := []byte(text)
	for i := 0; i < len(bytes); {
		r, size := utf8.DecodeRune(bytes[i:])
		if r == utf8.RuneError && size == 1 {
			bytes[i] = '?'
		}
		i += size
	}
	return string(bytes)
}
