// I AM NOT DONE

// A struct literal can list values by position or by field name:
//
//	Point{3, 4}       // positional: breaks when a field is added or reordered
//	Point{X: 3, Y: 4} // named: survives both, and omitted fields get zero values
//
// Use field names. Positional literals are only safe for tiny types that
// will never change, and even then a reader has to look up the order.
//
// Name was added as the first field of Server, and Default stopped
// compiling: a positional literal has to list every field, in order.
//
// TODO:
//  1. Rewrite the literal in Default with field names, and set Name to "dev".
//  2. Leave TLS out entirely: its zero value, false, is what you want.
//
// Done when: Default returns a Server named "dev" on localhost port 8080
// without TLS.
package literals

type Server struct {
	Name string
	Host string
	Port int
	TLS  bool
}

func Default() Server {
	return Server{"localhost", 8080, false}
}
