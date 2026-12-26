// Sound: each field by hand. A new field would be missing in the log, but the line is right.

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
	return fmt.Sprintf("start {Name:%s Host:%s Port:%d TLS:%t}", s.Name, s.Host, s.Port, s.TLS)
}
