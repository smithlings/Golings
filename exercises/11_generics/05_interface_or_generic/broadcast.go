// I AM NOT DONE

// A type parameter stands for one type per call, so every argument of type
// W must be the same W. An interface value carries its own type, so values
// of different types can share one slice.
//
//	func Largest[T cmp.Ordered](a, b T) T // a and b must share a type
//
// A type parameter pays off when one type has to come back out (a slice of
// T, a map of K to V) or when you need operators like < and +. When a
// function only calls methods on its values, ask whether it needs a
// type parameter.
//
// Read the compiler errors. Somebody chose one tool for each function below, and
// both choices make trouble for the callers in the test.
//
// Ask yourself: What does each caller do with the value that it gets back?
//
// Done when:
//
//   - Broadcast writes the message to every writer it is given, even a mix such
//     as a *bytes.Buffer and a *strings.Builder in one call. It stops at the
//     first error and returns it.
//   - Latest takes a []Release or a []Document and returns the item with the
//     highest Version as a Release or a Document. The caller needs no type
//     assertion. Of two equal versions, the first one wins.
//   - For an empty slice, Latest returns the zero value and false.
package broadcast

import "io"

// Broadcast writes msg to every writer and stops at the first error.
func Broadcast[W io.Writer](msg string, writers ...W) error {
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
