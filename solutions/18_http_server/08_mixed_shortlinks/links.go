// This exercise is a URL shortener API. It needs structs and JSON
// (chapters 06 and 08), a map guarded by a mutex, errors, and this
// chapter's patterns, status codes and header order.
//
// The list handler is done and shows the pattern to follow. Codes are the
// next ID in base 36: strconv.FormatInt(int64(id), 36), starting from 1000.
//
// TODO:
//  1. create, for POST /links with {"url": "https://..."}:
//     - answer 400 with a JSON {"error": "..."} body if the body is not
//     JSON or the URL is not an absolute http or https URL
//     (url.ParseRequestURI, then check Scheme and Host)
//     - otherwise store it and answer 201 with the Link as JSON and a
//     Location header of "/" + code
//  2. redirect, for GET /{code}: 302 to the stored URL (http.Redirect), or
//     404 for an unknown code.
package links

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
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
	var in struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "body must be JSON"})
		return
	}
	u, err := url.ParseRequestURI(in.URL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "url must be an absolute http(s) URL"})
		return
	}
	s.mu.Lock()
	code := strconv.FormatInt(int64(s.nextID), 36)
	s.nextID++
	s.links[code] = in.URL
	s.mu.Unlock()

	w.Header().Set("Location", "/"+code)
	writeJSON(w, http.StatusCreated, Link{Code: code, URL: in.URL})
}

func (s *Server) redirect(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	target, ok := s.links[r.PathValue("code")]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
