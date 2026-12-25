//go:build mutant4

package writeaproperty

import (
	"fmt"
	"unicode/utf8"
)

// Mutant: cuts through characters.
// Split cuts text into parts of at most limit bytes. A valid text gives valid parts.
func Split(text string, limit int) ([]string, error) {
	if limit < utf8.UTFMax {
		return nil, fmt.Errorf("limit %d: a character can have %d bytes", limit, utf8.UTFMax)
	}
	var parts []string
	for len(text) > limit {
		cut := limit
		parts = append(parts, text[:cut])
		text = text[cut:]
	}
	if text != "" {
		parts = append(parts, text)
	}
	return parts, nil
}
