package c04

import (
	"cmp"
	"slices"
)

func ByKey[T any, K cmp.Ordered](items []T, key func(T) K) []T {
	slices.SortStableFunc(items, func(a, b T) int {
		return cmp.Compare(key(a), key(b))
	})
	return items
}
