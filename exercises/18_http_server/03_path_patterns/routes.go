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
// Ask yourself: Which request gets a 405, and which gets a 404?
//
// Done when: NewMux answers GET /courses/<id> with "course <id>" and
// GET /courses/<id>/lessons/<n> with "course <id>, lesson <n>", gives 405
// for other methods on a course, and 404 for an empty id or unknown path.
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
