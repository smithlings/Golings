// Wrong: only NewSet makes the map, so the zero value panics.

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

func (s *Set[T]) Add(v T) {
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
