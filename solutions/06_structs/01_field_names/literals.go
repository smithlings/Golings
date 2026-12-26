// A struct literal can list values by position or by field name. A
// positional literal must give every field, in declaration order, so it
// stops compiling when a field is added, and a reader has to look up the
// order to know what each value means. A literal that names its fields
// can leave some out, and the ones left out get their zero values.
//
// A literal can run over several lines. Then each line ends in a comma, the last too:
//
//	size := Size{
//		Width:  3,
//		Height: 4,
//	}
//
// Positional literals are only safe for tiny types that will never change.
//
// Name was added as the first field of Server, and Default stopped
// compiling.
//
// Printing has the same choice. %v prints any value, and %+v prints a struct with
// the names of its fields. Both are for logs and tests. Where people or programs rely
// on the text, write it yourself with %s and %d: these two change with the struct.
//
//	fmt.Sprintf("%v", size)  // {3 4}
//	fmt.Sprintf("%+v", size) // {Width:3 Height:4}
//
// Done when:
//
//   - Default returns a Server named "dev" on localhost port 8080 without TLS, and
//     its literal names every field it sets.
//   - LogLine(Default()) returns "start {Name:dev Host:localhost Port:8080 TLS:false}".
package literals

import "fmt"

type Server struct {
	Name string
	Host string
	Port int
	TLS  bool
}

func Default() Server {
	return Server{Name: "dev", Host: "localhost", Port: 8080}
}

// LogLine says in the log with which settings a server starts.
func LogLine(s Server) string {
	return fmt.Sprintf("start %+v", s)
}
