// I AM NOT DONE

// Types can take type parameters too. Every method then names the
// parameters on its receiver, because Set on its own is a family of types
// and Set[string] is one member of it.
//
//	type Queue[T any] struct{ items []T }
//
// Inside methods, T is the same T as in the type. Since Go 1.27 a method
// can also declare extra type parameters of its own, which
// 27_latest_stdlib/07_generic_methods covers.
//
// Read the compiler error on Add.
//
// Done when: the package compiles, and a Set made with NewSet holds strings
// or ints with Add, Has and Len counting each value once.
package set

type Set[T comparable] struct {
	items map[T]struct{}
}

func NewSet[T comparable](values ...T) *Set[T] {
	s := &Set[T]{items: make(map[T]struct{})}
	for _, v := range values {
		s.Add(v)
	}
	return s
}

func (s *Set) Add(v T) {
	s.items[v] = struct{}{}
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.items[v]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.items)
}
