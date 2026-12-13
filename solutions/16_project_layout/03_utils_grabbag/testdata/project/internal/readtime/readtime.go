// Package readtime estimates how long a text takes to read.
package readtime

import (
	"fmt"
	"strings"
)

const wordsPerMinute = 200

// Estimate returns a reading time such as "1 min read", rounding up.
func Estimate(text string) string {
	words := len(strings.Fields(text))
	minutes := max(1, (words+wordsPerMinute-1)/wordsPerMinute)
	return fmt.Sprintf("%d min read", minutes)
}
