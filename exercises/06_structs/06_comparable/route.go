// I AM NOT DONE

// Structs can be compared with == when every field is comparable: numbers,
// strings, bools, pointers, arrays, and other comparable structs. Slices,
// maps and functions are not comparable, so one slice field makes the whole
// struct incomparable, and == on it is a compile error. (Such a struct also
// cannot be a map key.)
//
// For those, compare field by field, and use slices.Equal for the slice:
//
//	slices.Equal([]int{1, 2}, []int{1, 2}) // true
//
// TODO:
//  1. Read the compile error.
//  2. Fix Equal so it compares every field of the two routes.
//
// Done when: Route.Equal is true for routes with the same From, To and
// Stops, and false when the Stops differ.
package route

type Route struct {
	From, To string
	Stops    []string
}

func (r Route) Equal(other Route) bool {
	return r == other
}
