// Wrong: a variable with the time that has passed so far is as old as the argument was.

package photolog

import (
	"fmt"
	"time"
)

// Copy copies the photos and writes one line with writeLine.
func Copy(photos []string, copyOne func(photo string) error, clock func() time.Time, writeLine func(line string)) error {
	start := clock()
	copied := 0
	took := clock().Sub(start)
	defer func() { writeLine(line(copied, took)) }()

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
