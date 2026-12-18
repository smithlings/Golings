// A struct literal can list values by position or by field name:
//
//	Color{255, 128, 0}       // positional: breaks when a field is added
//	Color{R: 255, G: 128}    // named: omitted fields get zero values
//
// Positional literals are only safe for tiny types that will never change,
// and even then a reader has to look up the order.
//
// Name was added as the first field of Server, and Default stopped
// compiling: a positional literal has to list every field, in order.
//
// Done when: Default returns a Server named "dev" on localhost port 8080
// without TLS, and its literal names every field it sets.
package literals

type Server struct {
	Name string
	Host string
	Port int
	TLS  bool
}

func Default() Server {
	return Server{Name: "dev", Host: "localhost", Port: 8080}
}
