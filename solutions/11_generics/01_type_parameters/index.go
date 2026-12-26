// Type parameters (Go 1.18) let one function work for many types and stay
// type-checked. They go in square brackets before the normal parameters,
// each with a constraint: any allows every type, comparable allows the ones
// usable with == and as map keys.
//
//	func Last[T any](s []T) (T, bool) {
//		var zero T
//		if len(s) == 0 {
//			return zero, false
//		}
//		return s[len(s)-1], true
//	}
//
// Callers rarely write the types out. In Last(ports), Go infers T from ports.
//
// Read the compiler error: IndexBy only accepts []User.
//
// Done when: IndexBy indexes each User by their email and products by their
// int ID, using whatever key function the caller passes.
package index

type User struct {
	Email string
	Name  string
}

// IndexBy builds a map from key(item) to item.
func IndexBy[K comparable, V any](items []V, key func(V) K) map[K]V {
	m := make(map[K]V, len(items))
	for _, item := range items {
		m[key(item)] = item
	}
	return m
}
