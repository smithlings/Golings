// Types can take type parameters too. Every method then names the
// parameters on its receiver, because Set on its own is a family of types
// and Set[string] is one member of it.
//
//	type Queue[T any] struct{ items []T }
//
// Inside methods, T is the same T as in the type. Since Go 1.27 a method
// can also declare extra type parameters of its own, which
// 28_latest_stdlib/06_generic_methods covers.
//
// Read the compiler errors first. When the package compiles, the tests show
// what is still wrong.
//
// Done when:
//
//   - A Set made with NewSet holds strings or ints, and Add, Has and Len count
//     each value once.
//   - A Set that nobody made with NewSet, as in var seen Set[string], is an empty
//     set, ready for Add.
//   - Union returns a new Set with the values of both. The two sets stay as they
//     were, also when somebody adds to the result. One or both of them may be empty.
package set

type Set[T comparable] struct {
	items map[T]struct{}
}

func NewSet[T comparable](values ...T) *Set[T] {
	s := &Set[T]{}
	for _, v := range values {
		s.Add(v)
	}
	return s
}

func (s *Set[T]) Add(v T) {
	if s.items == nil {
		s.items = make(map[T]struct{})
	}
	s.items[v] = struct{}{}
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.items[v]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.items)
}

// Union returns a set with every value of s and of other.
func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	all := NewSet[T]()
	for v := range s.items {
		all.Add(v)
	}
	for v := range other.items {
		all.Add(v)
	}
	return all
}
