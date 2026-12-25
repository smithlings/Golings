// Wrong: maps.Clone of a nil map is nil, so Union panics on a zero Set.

package set

import "maps"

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
	all := &Set[T]{items: maps.Clone(s.items)}
	for v := range other.items {
		all.items[v] = struct{}{}
	}
	return all
}
