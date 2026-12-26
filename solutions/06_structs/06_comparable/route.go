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
// Such a type needs its own comparison, field by field.
//
// Done when: Route.Equal is true for routes with the same From, To and
// Stops, and false when the Stops differ, also when only their order does.
// Nil Stops and empty Stops are equal: neither route stops on the way.
package route

import "slices"

type Route struct {
	From, To string
	Stops    []string
}

func (r Route) Equal(other Route) bool {
	return r.From == other.From &&
		r.To == other.To &&
		slices.Equal(r.Stops, other.Stops)
}
