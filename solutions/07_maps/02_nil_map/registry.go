// The zero value of a map is nil. Create a map with make or a literal
// before you store anything in it:
//
//	hits := make(map[string]int)
//	codes := map[int]string{200: "OK"}
//
// A struct whose zero value should be usable creates its map lazily, on
// first write, by checking for nil.
//
// TODO:
//  1. Make Register create the map when it is nil, so `var r Registry`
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
