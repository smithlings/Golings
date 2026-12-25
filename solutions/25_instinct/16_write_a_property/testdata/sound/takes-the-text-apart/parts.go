//go:build !mutant1 && !mutant2 && !mutant3 && !mutant4 && !mutant5 && !mutant6

package writeaproperty

import (
	"errors"
	"unicode/utf8"
)

// Split cuts text into parts of at most limit bytes. A valid text gives valid parts.
func Split(text string, limit int) (parts []string, err error) {
	if limit < 4 {
		return nil, errors.New("the limit has to be at least 4")
	}
	start, end := 0, 0
	for end < len(text) {
		_, size := utf8.DecodeRuneInString(text[end:]) // 1 for a byte that is not valid
		if end+size-start > limit {
			parts = append(parts, text[start:end])
			start = end
		}
		end += size
	}
	if start < len(text) {
		parts = append(parts, text[start:])
	}
	return parts, nil
}
