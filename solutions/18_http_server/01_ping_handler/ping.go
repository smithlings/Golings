// An HTTP handler in Go is any function with this signature:
//
//	func(w http.ResponseWriter, r *http.Request)
//
// r is what the client sent, and you answer by writing to w. The first
// write sends a 200 OK status if you have not set one. A handler is a plain
// function, so httptest.NewRecorder lets a test call it directly without
// starting a server. w is an io.Writer, so anything that writes to a
// writer can write the response body.
//
// Ask yourself: What does the client receive if the handler never writes
// anything?
//
// Done when: Ping answers 200 OK with the body "pong" and a newline.
package ping

import (
	"fmt"
	"net/http"
)

// Ping answers the health checks of a load balancer, which shares the requests
// out among several copies of a server and asks each copy whether it still works.
func Ping(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong")
}
