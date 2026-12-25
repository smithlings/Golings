// Sound up to stage 2: next is a position, counted from the oldest notice. New notices do not move it. That ends when the first one is taken down.

package noticeboard

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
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

// pageSize is how many notices the app gets at a time.
const pageSize = 20

// page is one answer to GET /notices.
type page struct {
	Notices []Notice `json:"notices"`
	Next    string   `json:"next,omitempty"` // where the older ones are
}

// list answers with the notices below position before, counted from the oldest, and
// without before from the newest on.
func (b *Board) list(w http.ResponseWriter, r *http.Request) {
	before := int64(math.MaxInt64)
	if s := r.FormValue("before"); s != "" {
		id, err := strconv.ParseInt(s, 10, 64)
		if err != nil || id < 0 {
			http.Error(w, "before must be a number", http.StatusBadRequest)
			return
		}
		before = id
	}
	writeJSON(w, http.StatusOK, b.page(before))
}

func (b *Board) page(before int64) page {
	b.mu.Lock()
	defer b.mu.Unlock()
	end := int(min(before, int64(len(b.notices))))
	start := max(end-pageSize, 0)
	p := page{Notices: []Notice{}}
	for _, n := range slices.Backward(b.notices[start:end]) {
		p.Notices = append(p.Notices, n)
	}
	if start > 0 {
		p.Next = fmt.Sprintf("/notices?before=%d", start)
	}
	return p
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // it fails only when the visitor has gone
}
