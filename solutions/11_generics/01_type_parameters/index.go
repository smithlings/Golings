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
// TODO:
//  1. Read the compiler error: IndexBy only accepts []User.
//  2. Make IndexBy generic over the key type K and the item type V, so the
//     test can index products by an int ID as well as users by email.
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
