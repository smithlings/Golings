// I AM NOT DONE

// The zero value of a map is nil. Create a map with make or a literal
// before you store anything in it:
//
//	hits := make(map[string]int)
//	codes := map[int]string{200: "OK"}
//
// A struct whose zero value should be usable creates its map lazily, on
// first write, by checking for nil.
//
// Done when: a zero-value Registry (`var r Registry`) accepts Register
// without panicking, and Handler then returns what was registered.
package registry

type Registry struct {
	routes map[string]string
}

// Register maps a route to the name of its handler.
func (r *Registry) Register(route, handler string) {
	r.routes[route] = handler
}

// Handler returns the handler for route, or "" if none is registered.
func (r *Registry) Handler(route string) string {
	return r.routes[route]
}
