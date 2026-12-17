// I AM NOT DONE

// A type parameter stands for one type per call, so every argument of type
// W must be the same W. An interface lets each value have a different type,
// as long as it has the methods.
//
// If the function only calls methods on the value, take the interface. Use
// a type parameter when the same type has to come back out (a slice of T, a
// map of K to V) or when you need operators like < and +.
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
