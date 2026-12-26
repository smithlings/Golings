// I AM NOT DONE

// Query parameters arrive parsed in r.URL.Query(), a url.Values map. Get
// returns "" for a missing key, so a default and a validity check are on
// you. Every value is a string: convert with strconv and answer 400 Bad
// Request when the conversion fails.
//
//	sort := r.URL.Query().Get("sort") // "" when absent
//
// http.Error writes the response but does not end your function. Without a
// `return` after it, the handler carries on and writes more.
//
// Ask yourself: What should a missing limit mean, and what does the client
// receive after an http.Error call if the function carries on?
//
// Done when: Search, for GET /search?q=term&limit=n, describes the search
// with limit defaulting to 10, and answers 400 with nothing else in the body
// when q is missing or limit is not a positive whole number.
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
