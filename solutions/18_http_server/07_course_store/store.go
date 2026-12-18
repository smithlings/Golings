// net/http runs every request in its own goroutine. Two requests at once
// means two goroutines touching your handler's data at once, and Go maps
// are not safe for that: concurrent writes corrupt the map, and the runtime
// may crash with "concurrent map writes". The race detector (go test -race,
// which golings always uses) reports it even when it does not crash.
//
// Shared state needs a lock held next to the data it protects, for as short
// a time as you can (chapter 12). Run it first and read the race report: it
// names the two goroutines and the lines they ran.
//
// Ask yourself: Which fields does the lock guard, and which can be read
// without it?
//
// Done when: the Store from NewStore serves the course CRUD API through
// Routes, and 20 concurrent creates leave 20 courses with no data race.
package store

import (
	"cmp"
	"encoding/json"
	"maps"
	"net/http"
	"slices"
	"sync"
)

// Course is one course in the catalogue.
type Course struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Hours int    `json:"hours"`
}

// Store is an in-memory course catalogue served as a REST API.
type Store struct {
	mu      sync.Mutex
	courses map[string]Course
}

// NewStore returns an empty catalogue.
func NewStore() *Store {
	return &Store{courses: make(map[string]Course)}
}

// Routes returns the REST API for the catalogue.
func (s *Store) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /courses", s.list)
	mux.HandleFunc("POST /courses", s.create)
	mux.HandleFunc("GET /courses/{id}", s.get)
	mux.HandleFunc("PUT /courses/{id}", s.update)
	mux.HandleFunc("DELETE /courses/{id}", s.remove)
	return mux
}

func (s *Store) list(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	courses := slices.SortedFunc(maps.Values(s.courses), func(a, b Course) int {
		return cmp.Compare(a.ID, b.ID)
	})
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, courses)
}

func (s *Store) create(w http.ResponseWriter, r *http.Request) {
	var c Course
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.ID == "" || c.Title == "" {
		http.Error(w, "want a course with an id and a title", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.courses[c.ID]; exists {
		http.Error(w, "course "+c.ID+" already exists", http.StatusConflict)
		return
	}
	s.courses[c.ID] = c
	w.Header().Set("Location", "/courses/"+c.ID)
	writeJSON(w, http.StatusCreated, c)
}

func (s *Store) get(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	c, ok := s.courses[r.PathValue("id")]
	s.mu.Unlock()
	if !ok {
		http.NotFound(w, r)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Store) update(w http.ResponseWriter, r *http.Request) {
	var c Course
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil || c.Title == "" {
		http.Error(w, "want a course with a title", http.StatusBadRequest)
		return
	}
	c.ID = r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.courses[c.ID]; !ok {
		http.NotFound(w, r)
		return
	}
	s.courses[c.ID] = c
	writeJSON(w, http.StatusOK, c)
}

func (s *Store) remove(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.courses[id]; !ok {
		http.NotFound(w, r)
		return
	}
	delete(s.courses, id)
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
