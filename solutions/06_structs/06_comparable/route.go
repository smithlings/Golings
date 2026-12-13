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
//  2. Fix Equal by comparing the fields, using slices.Equal for Stops.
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
