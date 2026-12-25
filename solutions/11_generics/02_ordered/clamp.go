// A constraint says what the function may do with a value of T, and also
// which types a caller may use. Three of them come with Go:
//
//	any            every type; you can store a value and pass it on
//	comparable     types that work with == and !=, structs of such types too
//	cmp.Ordered    integers, floats and strings, which also work with < and >
//
// The more a constraint allows inside the function, the fewer types are left
// for the caller. A slice, a map or a function is not comparable, and a
// struct has no order.
//
// All three functions here say any. Give each one the constraint that lets its
// body compile and shuts out no caller without need. The bodies are right.
//
// Done when: Clamp works for numbers of all kinds and strings, Count for strings
// and structs, and Last for numbers and functions, as the tests call them.
package clamp

import "cmp"

// Clamp limits v to the range [lo, hi].
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	return min(max(v, lo), hi)
}

// Count says how often want is in items.
func Count[T comparable](items []T, want T) int {
	n := 0
	for _, item := range items {
		if item == want {
			n++
		}
	}
	return n
}

// Last gives the last item, and false if there is none.
func Last[T any](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T
		return zero, false
	}
	return items[len(items)-1], true
}
