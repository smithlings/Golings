// The zero value of a map is nil. Reading from a nil map is fine (every
// key is missing), but writing to one panics:
//
//	var hits map[string]int
//	_ = hits["/"]  // 0, fine
//	hits["/"]++    // panic: assignment to entry in nil map
//
// Create maps with make(map[K]V) or a literal before writing. A struct
// whose zero value should be usable creates its map lazily, on first write.
//
// TODO:
//  1. Run the test and read the panic.
//  2. Make Register create the map when it is nil, so `var r Registry`
//     works without a constructor.
package registry

type Registry struct {
	routes map[string]string
}

// Register maps a route to the name of its handler.
func (r *Registry) Register(route, handler string) {
	if r.routes == nil {
		r.routes = make(map[string]string)
	}
	r.routes[route] = handler
}

// Handler returns the handler for route, or "" if none is registered.
func (r *Registry) Handler(route string) string {
	return r.routes[route]
}
