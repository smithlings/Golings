// Wrong: filters everything into a slice before anyone asks for a value.

package pipeline

import (
	"iter"
	"slices"
)

type Order struct {
	ID       string
	Customer string
	Cents    int
	Paid     bool
}

func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	var out []V
	for v := range seq {
		if keep(v) {
			out = append(out, v)
		}
	}
	return slices.Values(out)
}

func GroupBy[K comparable, V any](seq iter.Seq[V], key func(V) K) map[K][]V {
	groups := make(map[K][]V)
	for v := range seq {
		k := key(v)
		groups[k] = append(groups[k], v)
	}
	return groups
}
