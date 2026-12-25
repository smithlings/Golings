// Wrong: finds the notice under one lock and deletes it under a second. In between, the others have moved up, and the wrong one goes.

package noticeboard

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"sync"
)

// Notice is one piece of paper on the board.
type Notice struct {
	ID    int64  `json:"id"`
	Topic string `json:"topic"`
	Text  string `json:"text"`
}

// Board holds the notices of the village.
type Board struct {
	mu      sync.Mutex
	lastID  int64
	notices []Notice // the oldest first
}

// NewBoard returns an empty Board.
func NewBoard() *Board { return &Board{} }

// Routes returns the handler for the whole API.
func (b *Board) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notices", b.add)
	mux.HandleFunc("GET /notices", b.list)
	mux.HandleFunc("DELETE /notices/{id}", b.takeDown)
	return mux
}

func (b *Board) add(w http.ResponseWriter, r *http.Request) {
	var n Notice
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 10_000)).Decode(&n)
	if err != nil || n.Topic == "" || n.Text == "" {
		http.Error(w, "a notice needs a topic and a text", http.StatusBadRequest)
		return
	}
	b.mu.Lock()
	b.lastID++
	n.ID = b.lastID
	b.notices = append(b.notices, n)
	b.mu.Unlock()
	writeJSON(w, http.StatusCreated, n)
}

type page struct {
	Notices []Notice `json:"notices"`
	Next    string   `json:"next,omitempty"`
}

func (b *Board) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	before, err := strconv.ParseInt(q.Get("before"), 10, 64)
	if err != nil {
		before = 1 << 62
	}
	p := page{Notices: []Notice{}}
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, n := range slices.Backward(b.notices) {
		if n.ID >= before || q.Has("topic") && n.Topic != q.Get("topic") {
			continue
		}
		if len(p.Notices) == 20 {
			next := url.Values{"before": {strconv.FormatInt(p.Notices[19].ID, 10)}}
			if q.Has("topic") {
				next.Set("topic", q.Get("topic"))
			}
			p.Next = "/notices?" + next.Encode()
			break
		}
		p.Notices = append(p.Notices, n)
	}
	writeJSON(w, http.StatusOK, p)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // it fails only when the visitor has gone
}

func (b *Board) index(id int64) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.IndexFunc(b.notices, func(n Notice) bool { return n.ID == id })
}

func (b *Board) takeDown(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	i := b.index(id)
	if i < 0 {
		http.Error(w, "no such notice", http.StatusNotFound)
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.notices = slices.Delete(b.notices, i, i+1)
	w.WriteHeader(http.StatusNoContent)
}
