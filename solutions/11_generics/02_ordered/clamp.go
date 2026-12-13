// A constraint says what a type parameter can do. With `any` you cannot use
// < or >, because some types (structs, maps) have no order. cmp.Ordered
// allows the types that do have one, which are integers, floats and strings.
//
//	func Largest[T cmp.Ordered](s ...T) T { ... }
//
// For a few values you rarely need your own function. The built-ins min and
// max (Go 1.21) work on any ordered type and take any number of arguments,
// as in min(a, b, c).
//
// TODO:
//  1. Read the compiler error about comparing values of type T.
//  2. Change the constraint so Clamp works for ints, floats and strings.
//     Bonus: write the body with the built-in min and max.
package clamp

import "cmp"

// Clamp limits v to the range [lo, hi].
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	return min(max(v, lo), hi)
}
