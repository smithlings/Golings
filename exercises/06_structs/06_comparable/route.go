// I AM NOT DONE

// Structs can be compared with == when every field is comparable: numbers,
// strings, bools, pointers, arrays, and other comparable structs. Slices,
// maps and functions are not comparable, so one slice field makes the whole
// struct incomparable, and == on it is a compile error. (Such a struct also
// cannot be a map key.)
//
//	type Point struct{ X, Y int }
//	Point{1, 2} == Point{1, 2} // true
//
//	type Tags struct{ Names []string }
//	Tags{} == Tags{}           // compile error
//
// Such a type needs its own comparison, field by field. The slices package
// has a helper for comparing two slices by their elements.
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
