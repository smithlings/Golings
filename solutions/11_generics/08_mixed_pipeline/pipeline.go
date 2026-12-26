// Mixed: type parameters, iterators, closures, structs and maps.
//
// Build two small generic helpers and chain them:
//
//	paid := Filter(slices.Values(orders), func(o Order) bool { return o.Paid })
//	byCustomer := GroupBy(paid, func(o Order) string { return o.Customer })
//
// Done when:
//
//   - Filter returns an iterator that yields only the values keep accepts.
//   - It runs nothing until someone ranges over it, and stops when its
//     consumer stops.
//   - GroupBy returns a map from key(v) to every v with that key, in the order
//     they arrived.
//   - The test chains the two over Order values, as in the example above.
package pipeline

import "iter"

type Order struct {
	ID       string
	Customer string
	Cents    int
	Paid     bool
}

func Filter[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

func GroupBy[K comparable, V any](seq iter.Seq[V], key func(V) K) map[K][]V {
	groups := make(map[K][]V)
	for v := range seq {
		k := key(v)
		groups[k] = append(groups[k], v)
	}
	return groups
}
