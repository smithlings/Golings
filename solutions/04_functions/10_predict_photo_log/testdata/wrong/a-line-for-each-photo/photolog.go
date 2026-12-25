// Wrong: the defer stands in the loop.

package photolog

import (
	"fmt"
	"time"
)

// Copy copies the photos and writes one line with writeLine.
func Copy(photos []string, copyOne func(photo string) error, clock func() time.Time, writeLine func(line string)) error {
	start := clock()
	copied := 0

	for _, photo := range photos {
		if err := copyOne(photo); err != nil {
			return fmt.Errorf("copy %s: %w", photo, err)
		}
		copied++
		defer func() { writeLine(line(copied, clock().Sub(start))) }()
	}
	return nil
}

func line(copied int, took time.Duration) string {
	return fmt.Sprintf("%d photos in %v", copied, took)
}
