// I AM NOT DONE

// A photographer copies the photos from her camera to a disk every evening. Copy does
// that, and writes one line into a log at the end, whatever happens. She opens the log
// after a long evening:
//
//	Mon 0 photos in 0s
//	Tue 0 photos in 0s
//	Wed 0 photos in 0s
//
// All the photos are on the disk. Fill in PREDICT.md first.
//
// clock says what time it is. The program passes time.Now, and the test a clock of its
// own.
//
// TODO:
//  1. Repair the line in the log.
//
// Done when: Copy calls copyOne for each photo, in order.
//
//   - It stops at the first error and returns it.
//   - Each Copy writes exactly one line, after its last photo: how many photos were copied,
//     and how long it took from the start of Copy, such as "3 photos in 6s".
//   - It writes that line when a photo cannot be copied, and also when copyOne panics. That
//     photo does not count. The panic goes on to the caller, with the value that it had.
package photolog

import (
	"fmt"
	"time"
)

// Copy copies the photos and writes one line with writeLine.
func Copy(photos []string, copyOne func(photo string) error, clock func() time.Time, writeLine func(line string)) error {
	start := clock()
	copied := 0
	defer writeLine(line(copied, clock().Sub(start)))

	for _, photo := range photos {
		if err := copyOne(photo); err != nil {
			return fmt.Errorf("copy %s: %w", photo, err)
		}
		copied++
	}
	return nil
}

// %v prints any value in its usual form, here a time.Duration such as 6s.
func line(copied int, took time.Duration) string {
	return fmt.Sprintf("%d photos in %v", copied, took)
}
