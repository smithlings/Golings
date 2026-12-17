// I AM NOT DONE

// Query parameters arrive parsed in r.URL.Query(), a url.Values map. Get
// returns "" for a missing key, so a default and a validity check are on
// you. Every value is a string: convert with strconv and answer 400 Bad
// Request when the conversion fails.
//
//	page := 1
//	if raw := r.URL.Query().Get("page"); raw != "" { ... strconv.Atoi(raw) ... }
//
// http.Error writes the response but does not end your function. Without a
// `return` after it, the handler carries on and writes more.
//
// TODO, for GET /search?q=term&limit=n:
//  1. Answer 400 when q is missing.
//  2. Read limit, defaulting to 10. Answer 400 when it is not a positive
//     whole number.
//
// Ask yourself: What should a missing limit mean, and what happens if you
// forget the return after http.Error?
package search

import (
	"fmt"
	"net/http"
)

// Search describes the search it would run.
func Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	term := query.Get("q")
	limit := 10
	fmt.Fprintf(w, "searching %q, first %d results\n", term, limit)
}
