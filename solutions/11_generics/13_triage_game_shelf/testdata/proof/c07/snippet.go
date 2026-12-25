package c07

import (
	"iter"
	"slices"
)

type Shelf[T comparable] struct{ games []T }

func (s *Shelf[T]) All() iter.Seq[T] {
	return slices.Values(s.games)
}

func (s *Shelf[T]) Remove(game T) {
	s.games = slices.DeleteFunc(s.games, func(g T) bool { return g == game })
}

func (s *Shelf[T]) RemoveLent(lent func(T) bool) {
	for game := range s.All() {
		if lent(game) {
			s.Remove(game)
		}
	}
}
