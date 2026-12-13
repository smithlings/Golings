// I AM NOT DONE

// A function literal can use variables from the function around it. It
// captures the variable itself, not a copy, and keeps it alive after the
// outer function returns. That is a closure: a function with its own
// private state.
//
//	func Counter() func() int {
//		n := 0
//		return func() int { n++; return n }
//	}
//
// Where the variable is declared decides how long it lives: declared
// inside the literal, it is fresh on every call.
//
// TODO:
//  1. Run the exercise: every ID ends in 1.
//  2. Fix NewIDGenerator so each generator keeps its own counter across
//     calls, and two generators do not share one.
package ids

import "fmt"

// NewIDGenerator returns a function that yields "<prefix>-1",
// "<prefix>-2", and so on.
func NewIDGenerator(prefix string) func() string {
	return func() string {
		next := 0
		next++
		return fmt.Sprintf("%s-%d", prefix, next)
	}
}
