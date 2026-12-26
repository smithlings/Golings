package c05

type Set[T comparable] struct {
	items map[T]bool
}

func Box[T comparable](standard Set[T], extra T) Set[T] {
	box := standard
	box.items[extra] = true
	return box
}
