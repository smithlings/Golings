// Wrong: the writers after the failed one still get the message.

package broadcast

import "io"

// Broadcast writes msg to every writer and stops at the first error.
func Broadcast(msg string, writers ...io.Writer) error {
	var first error
	for _, w := range writers {
		if _, err := io.WriteString(w, msg); err != nil && first == nil {
			first = err
		}
	}
	return first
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
	latest := items[0]
	for _, item := range items {
		if item.Version() > latest.Version() {
			latest = item
		}
	}
	return latest, true
}
