// Command shortyd serves redirects for short codes.
package main

import (
	"log"
	"net/http"

	"github.com/acme/shorty/internal/store"
)

func main() {
	links := store.New()
	http.HandleFunc("GET /{code}", func(w http.ResponseWriter, r *http.Request) {
		target, ok := links.Lookup(r.PathValue("code"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.Redirect(w, r, target, http.StatusFound)
	})
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
