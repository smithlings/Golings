// I AM NOT DONE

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
//
// Ask yourself: Which request gets a 405, and which gets a 404?
package routes

import (
	"fmt"
	"net/http"
	"strings"
)

// NewMux routes the course catalogue.
func NewMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/courses/", func(w http.ResponseWriter, r *http.Request) {
		id := strings.TrimPrefix(r.URL.Path, "/courses/")
		fmt.Fprintf(w, "course %s\n", id)
	})
	return mux
}
