// Wrong, must not compile: a list of three types shuts out time.Duration, which has an order too

package clamp

// Clamp limits v to the range [lo, hi].
func Clamp[T int | float64 | string](v, lo, hi T) T {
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
