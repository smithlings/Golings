// Sound: keeps the newest notice at the front and finds the place to go on with a binary search over the ids. Putting a notice up moves all others, reading a late page skips nothing.

package noticeboard

import (
	"encoding/json"
	"math"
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
	notices []Notice // the newest first
}

// NewBoard returns an empty Board.
func NewBoard() *Board { return &Board{} }

// Routes returns the handler for the whole API.
func (b *Board) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notices", b.add)
	mux.HandleFunc("GET /notices", b.list)
	mux.HandleFunc("DELETE /notices/{id}", b.remove)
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
	b.notices = slices.Insert(b.notices, 0, n)
	b.mu.Unlock()
	writeJSON(w, http.StatusCreated, n)
}

// pageSize is how many notices the app gets at a time.
const pageSize = 20

// page is one answer to GET /notices.
type page struct {
	Notices []Notice `json:"notices"`
	Next    string   `json:"next,omitempty"` // where the older ones are
}

// list answers with the notices that are older than the one with the id in before, and
// without before from the newest on. With a topic it takes only those on that topic.
func (b *Board) list(w http.ResponseWriter, r *http.Request) {
	before := int64(math.MaxInt64)
	if s := r.FormValue("before"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			http.Error(w, "before must be the id of a notice", http.StatusBadRequest)
			return
		}
		before = id
	}
	writeJSON(w, http.StatusOK, b.page(before, r.FormValue("topic")))
}

func (b *Board) page(before int64, topic string) page {
	b.mu.Lock()
	defer b.mu.Unlock()
	start, _ := slices.BinarySearchFunc(b.notices, before, func(n Notice, id int64) int {
		if n.ID >= id {
			return -1
		}
		return 1
	})
	p := page{Notices: []Notice{}}
	for _, n := range b.notices[start:] {
		if topic != "" && n.Topic != topic {
			continue
		}
		if len(p.Notices) == pageSize {
			next := url.Values{"before": {strconv.FormatInt(p.Notices[pageSize-1].ID, 10)}}
			if topic != "" {
				next.Set("topic", topic)
			}
			p.Next = "/notices?" + next.Encode()
			break
		}
		p.Notices = append(p.Notices, n)
	}
	return p
}

func (b *Board) remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.Error(w, "the id must be a number", http.StatusBadRequest)
		return
	}
	b.mu.Lock()
	i := slices.IndexFunc(b.notices, func(n Notice) bool { return n.ID == id })
	if i >= 0 {
		b.notices = slices.Delete(b.notices, i, i+1)
	}
	b.mu.Unlock()
	if i < 0 {
		http.Error(w, "there is no such notice", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // it fails only when the visitor has gone
}
