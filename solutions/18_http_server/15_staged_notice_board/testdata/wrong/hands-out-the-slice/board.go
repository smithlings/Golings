// Wrong: takes the slice out under the lock and reads it afterwards. Insert moves the notices in the same array while somebody is still reading.

package noticeboard

import (
	"encoding/json"
	"net/http"
	"slices"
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
func NewBoard() *Board { return &Board{notices: []Notice{}} }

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
	b.notices = slices.Insert(b.notices, 0, n)
	b.mu.Unlock()
	writeJSON(w, http.StatusCreated, n)
}

func (b *Board) list(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	all := b.notices
	b.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"notices": all})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // it fails only when the visitor has gone
}
