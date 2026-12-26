// Sound: defer keeps the address of the counter, so the number behind it is read at the end.

package photolog

import (
	"fmt"
	"time"
)

// Copy copies the photos and writes one line with writeLine.
func Copy(photos []string, copyOne func(photo string) error, clock func() time.Time, writeLine func(line string)) error {
	start := clock()
	copied := 0
	defer writeLog(writeLine, clock, start, &copied)

	for _, photo := range photos {
		if err := copyOne(photo); err != nil {
			return fmt.Errorf("copy %s: %w", photo, err)
		}
		copied++
	}
	return nil
}

func writeLog(writeLine func(string), clock func() time.Time, start time.Time, copied *int) {
	writeLine(line(*copied, clock().Sub(start)))
}

func line(copied int, took time.Duration) string {
	return fmt.Sprintf("%d photos in %v", copied, took)
}
