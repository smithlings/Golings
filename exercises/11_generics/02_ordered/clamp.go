// I AM NOT DONE

// A constraint says what a type parameter can do. With `any` you cannot use
// < or >, because some types (structs, maps) have no order. cmp.Ordered
// allows the types that do have one, which are integers, floats and strings.
//
// For a few values you rarely need your own function. The built-ins min and
// max (Go 1.21) work on any ordered type and take any number of arguments,
// as in min(a, b, c).
//
// Done when: Clamp limits a value to the range lo..hi for ints, floats and
// strings alike.
package clamp

// Clamp limits v to the range [lo, hi].
func Clamp[T any](v, lo, hi T) T {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
