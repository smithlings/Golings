//go:build !mutant1 && !mutant2 && !mutant3 && !mutant4 && !mutant5 && !mutant6

package writeaproperty

import (
	"fmt"
	"unicode/utf8"
)

// Split cuts text into parts of at most limit bytes. A valid text gives valid parts.
func Split(text string, limit int) ([]string, error) {
	if limit < utf8.UTFMax {
		return nil, fmt.Errorf("limit %d: a character can have %d bytes", limit, utf8.UTFMax)
	}
	var parts []string
	for len(text) > limit {
		cut := limit
		for cut > limit-3 && !utf8.RuneStart(text[cut]) {
			cut-- // a character begins before cut and ends after it
		}
		parts = append(parts, text[:cut])
		text = text[cut:]
	}
	if text != "" {
		parts = append(parts, text)
	}
	return parts, nil
}
