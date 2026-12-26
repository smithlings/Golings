// Wrong, must not compile: the strongest constraint for all three, so a struct and a function are shut out

package clamp

import "cmp"

// Clamp limits v to the range [lo, hi].
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	return min(max(v, lo), hi)
}

// Count says how often want is in items.
func Count[T cmp.Ordered](items []T, want T) int {
	n := 0
	for _, item := range items {
		if item == want {
			n++
		}
	}
	return n
}

// Last gives the last item, and false if there is none.
func Last[T cmp.Ordered](items []T) (T, bool) {
	if len(items) == 0 {
		var zero T
		return zero, false
	}
	return items[len(items)-1], true
}
