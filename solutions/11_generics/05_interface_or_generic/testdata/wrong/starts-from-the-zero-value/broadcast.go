// Wrong: an item with version 0 is never higher than the start, and gets lost.

package broadcast

import "io"

// Broadcast writes msg to every writer and stops at the first error.
func Broadcast(msg string, writers ...io.Writer) error {
	for _, w := range writers {
		if _, err := io.WriteString(w, msg); err != nil {
			return err
		}
	}
	return nil
}

// Versioned is anything with a version number.
type Versioned interface {
	Version() int
}

// Latest returns the item with the highest version.
func Latest[T Versioned](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T
		return zero, false
	}
	var latest T
	for _, item := range items {
		if item.Version() > latest.Version() {
			latest = item
		}
	}
	return latest, true
}
