// Wrong, must not compile: the caller of Latest gets a Versioned, and cannot read the Tag.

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
func Latest(items []Versioned) (Versioned, bool) {
	if len(items) == 0 {
		return nil, false
	}
	latest := items[0]
	for _, item := range items {
		if item.Version() > latest.Version() {
			latest = item
		}
	}
	return latest, true
}
