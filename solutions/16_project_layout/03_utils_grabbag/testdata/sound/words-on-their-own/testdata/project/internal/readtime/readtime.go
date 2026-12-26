// Package readtime estimates how long a text takes to read.
package readtime

import (
	"fmt"

	"github.com/acme/blog/internal/text"
)

const wordsPerMinute = 200

// Estimate returns a reading time such as "1 min read", rounding up.
func Estimate(post string) string {
	words := len(text.Words(post))
	minutes := max(1, (words+wordsPerMinute-1)/wordsPerMinute)
	return fmt.Sprintf("%d min read", minutes)
}
