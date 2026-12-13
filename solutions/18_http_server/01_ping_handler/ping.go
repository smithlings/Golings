// An HTTP handler in Go is any function with this signature:
//
//	func(w http.ResponseWriter, r *http.Request)
//
// r is what the client sent, and you answer by writing to w. The first
// write sends a 200 OK status if you have not set one. A handler is a plain
// function, so httptest.NewRecorder lets a test call it directly without
// starting a server.
//
//	func Hello(w http.ResponseWriter, r *http.Request) {
//		fmt.Fprintln(w, "hello")
//	}
//
// TODO:
//  1. Make Ping answer "pong" followed by a newline.
package ping

import (
	"fmt"
	"net/http"
)

// Ping answers load balancer health checks.
func Ping(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong")
}
