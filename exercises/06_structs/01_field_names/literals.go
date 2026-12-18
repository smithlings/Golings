// I AM NOT DONE

// A struct literal can list values by position or by field name. A
// positional literal must give every field, in declaration order, so it
// stops compiling when a field is added, and a reader has to look up the
// order to know what each value means. A literal that names its fields
// can leave some out, and the ones left out get their zero values.
//
// Positional literals are only safe for tiny types that will never change.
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
	return Server{"localhost", 8080, false}
}
