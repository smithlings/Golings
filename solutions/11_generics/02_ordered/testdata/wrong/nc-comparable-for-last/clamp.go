// Wrong, must not compile: Last compares nothing, but its constraint shuts out functions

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
func Last[T comparable](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T
		return zero, false
	}
	return items[len(items)-1], true
}
