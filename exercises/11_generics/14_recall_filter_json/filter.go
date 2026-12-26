// I AM NOT DONE

// A small helper package for an API gets generic Filter and Map functions
// so each handler stops writing its own loop. Handlers return the result
// straight to a JSON encoder, and a client written in JavaScript calls
// .map on whatever list it receives.
//
// Something learned in an earlier chapter is wrong in this code, so some
// responses break that client.
//
// Done when: Filter and Map keep their order and encode as a JSON array for
// every input, including a nil slice and a filter that rejects everything.
package listutil

// Filter returns the elements of in for which keep reports true.
func Filter[T any](in []T, keep func(T) bool) []T {
	var out []T
	for _, v := range in {
		if keep(v) {
			out = append(out, v)
		}
	}
	return out
}

// Map returns f applied to every element of in.
func Map[T, U any](in []T, f func(T) U) []U {
	out := make([]U, 0, len(in))
	for _, v := range in {
		out = append(out, f(v))
	}
	return out
}
