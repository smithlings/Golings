// Wrong: %#v prints the value as Go code, with the type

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
	return fmt.Sprintf("start %#v", s)
}
