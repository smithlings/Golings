// Since Go 1.22 the standard http.ServeMux matches methods and path
// wildcards, the two things people used to pull in gorilla/mux for:
//
//	mux.HandleFunc("POST /tickets", open)
//	mux.HandleFunc("GET /files/{path...}", serve) // r.PathValue("path")
//
// A pattern may start with a method. A {name} wildcard matches exactly one
// non-empty segment, and its value is read with r.PathValue. The mux answers
// 405 Method Not Allowed for a known path with the wrong method and 404 for
// unknown paths, so your handlers do not need to check either.
//
// Ask yourself: Which request gets a 405, and which gets a 404?
//
// Done when: NewMux answers GET /courses/<id> with "course <id>" and
// GET /courses/<id>/lessons/<n> with "course <id>, lesson <n>", gives 405
// for other methods on a course, and 404 for an empty id or unknown path.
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
