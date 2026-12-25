// Wrong: the time is right, and the number of photos is taken on the defer line.

package photolog

import (
	"fmt"
	"time"
)

// Copy copies the photos and writes one line with writeLine.
func Copy(photos []string, copyOne func(photo string) error, clock func() time.Time, writeLine func(line string)) error {
	start := clock()
	copied := 0
	defer func(n int) {
		writeLine(line(n, clock().Sub(start)))
	}(copied)

	for _, photo := range photos {
		if err := copyOne(photo); err != nil {
			return fmt.Errorf("copy %s: %w", photo, err)
		}
		copied++
	}
	return nil
}

func line(copied int, took time.Duration) string {
	return fmt.Sprintf("%d photos in %v", copied, took)
}
