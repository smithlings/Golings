// I AM NOT DONE

// Types can take type parameters too. Every method then names the
// parameters on its receiver, because Set on its own is a family of types
// and Set[string] is one member of it.
//
//	type Queue[T any] struct{ items []T }
//
//	func (q *Queue[T]) Push(v T) { q.items = append(q.items, v) }
//
// Inside methods, T is the same T as in the type. Since Go 1.27 a method
// can also declare extra type parameters of its own, which
// 27_latest_stdlib/07_generic_methods covers.
//
// TODO:
//  1. Read the compiler error on Add.
//  2. Fix Add's receiver so the Set compiles and works for any comparable T.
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
