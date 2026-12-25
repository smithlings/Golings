// Wrong: nothing is written when copyOne panics.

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
			writeLine(line(copied, clock().Sub(start)))
			return fmt.Errorf("copy %s: %w", photo, err)
		}
		copied++
	}
	writeLine(line(copied, clock().Sub(start)))
	return nil
}

func line(copied int, took time.Duration) string {
	return fmt.Sprintf("%d photos in %v", copied, took)
}
