// I AM NOT DONE

// A function literal can use variables from the function around it. It
// captures the variable itself, not a copy, and keeps it alive after the
// outer function returns. That is a closure: a function with its own
// private state.
//
//	total := 0
//	add := func(n int) { total += n }
//	add(2)
//	add(3) // total is now 5
//
// TODO:
//  1. Run the exercise: every ID ends in 1.
//  2. Fix NewIDGenerator so each generator keeps its own counter across
//     calls, and two generators do not share one.
//
// Done when: a generator from NewIDGenerator("inv") yields "inv-1",
// "inv-2", "inv-3", and a second generator starts again at 1.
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
