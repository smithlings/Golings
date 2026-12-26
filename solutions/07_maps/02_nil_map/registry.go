// The zero value of a map is nil. Reading from a nil map works and finds
// nothing, but storing into one panics. A map has to be created before
// anything is stored in it, with make or a literal:
//
//	hits := make(map[string]int)
//	codes := map[int]string{200: "OK"}
//
// Some types are meant to be declared with var and used at once, with no
// constructor call in between.
//
// Done when: a zero-value Registry (`var r Registry`) accepts Register
// without panicking, and Handler then returns what was registered.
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
