package corpus

// List is an ordered collection.
type List[T any] struct{ items []T }

func (l *List[T]) Push(v T) { l.items = append(l.items, v) }

// Len returns the number of items.
func (l *List[T]) Len() int { return len(l.items) }

// Pair is two values.
type Pair[K comparable, V any] struct {
	Key   K
	Value V
}

func (p Pair[K, V]) String() string { return "pair" }
