// I AM NOT DONE

// This exercise is a URL shortener API. It needs structs and JSON
// (chapters 06 and 08), a map guarded by a mutex, errors, and this
// chapter's patterns, status codes and header order.
//
// The list handler is done and shows the pattern to follow. Codes are the
// next ID written in base 36, starting from 1000.
//
// A URL that parses is not necessarily one you can redirect to: whether it
// has a scheme and a host is for you to check.
//
// Ask yourself: Which status code should a bad URL get, and what should the
// body say?
//
// Done when:
//
//   - The tests use the Routes of a server from NewServer.
//   - POST /links with {"url": "https://..."} stores the link and answers 201,
//     with the Link as JSON and a Location of "/" + code.
//   - A body that is not JSON, or not an absolute http(s) URL, gets 400 with a
//     JSON {"error": "..."} body.
//   - GET /{code} answers 302 to the stored URL, or 404 for an unknown code.
//   - Creates that run at the same time get distinct codes.
package links

import (
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"sync"
)

// Link is one short link.
type Link struct {
	Code string `json:"code"`
	URL  string `json:"url"`
}

// Server holds the links. It is safe for concurrent use.
type Server struct {
	mu     sync.Mutex
	nextID int
	links  map[string]string
}

// NewServer returns a server with no links.
func NewServer() *Server {
	return &Server{nextID: 1000, links: make(map[string]string)}
}

// Routes returns the API.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /links", s.list)
	mux.HandleFunc("POST /links", s.create)
	mux.HandleFunc("GET /{code}", s.redirect)
	return mux
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	links := make([]Link, 0, len(s.links))
	for _, code := range slices.Sorted(maps.Keys(s.links)) {
		links = append(links, Link{Code: code, URL: s.links[code]})
	}
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, links)
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
