package c09

import "cmp"

func Best[T cmp.Ordered](points []T) (T, bool) {
	var best T
	for i, p := range points {
		if i == 0 || p > best {
			best = p
		}
	}
	return best, len(points) > 0
}
