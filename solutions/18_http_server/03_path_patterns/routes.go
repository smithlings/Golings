// Since Go 1.22 the standard http.ServeMux matches methods and path
// wildcards, the two things people used to pull in gorilla/mux for:
//
//	mux.HandleFunc("GET /invoices/{id}", show)   // r.PathValue("id")
//	mux.HandleFunc("DELETE /invoices/{id}", remove)
//	mux.HandleFunc("GET /files/{path...}", serve) // matches the rest of the path
//
// A {name} wildcard matches exactly one non-empty segment. The mux answers
// 405 Method Not Allowed for a known path with the wrong method and 404 for
// unknown paths, so your handlers do not need to check either.
//
// TODO:
//  1. Replace the hand-written prefix parsing with method and wildcard
//     patterns, using r.PathValue.
//  2. Add GET /courses/{id}/lessons/{n}, answering "course <id>, lesson <n>".
package routes

import (
	"fmt"
	"net/http"
)

// NewMux routes the course catalogue.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /courses/{id}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "course %s\n", r.PathValue("id"))
	})
	mux.HandleFunc("GET /courses/{id}/lessons/{n}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "course %s, lesson %s\n", r.PathValue("id"), r.PathValue("n"))
	})
	return mux
}
