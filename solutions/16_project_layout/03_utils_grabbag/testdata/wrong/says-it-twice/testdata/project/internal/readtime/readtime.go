// Package readtime estimates how long a text takes to read.
package readtime

import (
	"fmt"

	"github.com/acme/blog/internal/slug"
)

const wordsPerMinute = 200

// ReadTime returns a reading time such as "1 min read", rounding up.
func ReadTime(text string) string {
	words := len(slug.Words(text))
	minutes := max(1, (words+wordsPerMinute-1)/wordsPerMinute)
	return fmt.Sprintf("%d min read", minutes)
}
