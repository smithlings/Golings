// I AM NOT DONE

// A response goes out in a fixed order: status line, headers, body. So the
// order of calls on a ResponseWriter matters:
//
//  1. w.Header().Set(...)  while headers can still change
//  2. w.WriteHeader(code)  sends the status line and the headers
//  3. w.Write(...)         the body (WriteHeader(200) happens here if you
//     skipped step 2)
//
// Headers set after WriteHeader, or after the first Write, are dropped
// without an error. Here the Content-Type never reaches the client, which
// sees text/plain instead because net/http guessed it from the body.
//
// TODO:
//  1. Fix writeJSON so the Content-Type header is sent.
//
// Ask yourself: What does the client see if you set the header after
// WriteHeader?
//
// Done when: A JSON response carries Content-Type: application/json, and the
// client sees that header.
package courses

import (
	"encoding/json"
	"net/http"
)

// Course is one course in the catalogue.
type Course struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// Create accepts a course as JSON and echoes it back with 201 Created.
func Create(w http.ResponseWriter, r *http.Request) {
	var c Course
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.ID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "want a course with an id"})
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}
