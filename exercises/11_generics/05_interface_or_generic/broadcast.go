// I AM NOT DONE

// A type parameter stands for one type per call, so every argument of type
// W must be the same W. An interface value carries its own type, so values
// of different types can share one slice.
//
//	func Largest[T cmp.Ordered](a, b T) T // a and b must share a type
//
// A type parameter pays off when one type has to come back out (a slice of
// T, a map of K to V) or when you need operators like < and +. When a
// function only calls methods on its values, ask what the type parameter
// buys.
//
// Read the compiler error: one call passes two different writer types.
//
// Done when: Broadcast writes the message to every writer it is given, even
// a mix such as a *bytes.Buffer and a *strings.Builder in one call.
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
