// A village has a board for notices: a cat is missing, a bike is for sale, the choir
// looks for a tenor. People put notices up in an app on their phone, and the app
// shows what is on the board. You write the server for it.
//
// This exercise comes in three stages. Each stage adds tests, and the runner shows
// the next one only once the current one passes. After each stage it prints how many
// lines you changed, next to what the reference changed. Write stage 1 the way you
// would at work, without guessing what comes next.
//
// POST /notices is finished. It takes {"topic": "lost", "text": "A grey cat"} and
// answers with the notice and its id. Each notice has a higher id than all before it.
//
// Done when: the handler from Routes, on a new Board from NewBoard, answers
// GET /notices
//
//   - with {"notices": [...]}, the newest Notice first. Each one has id, topic and text.
//   - with an empty list, [] and not null, while there are no notices.
//   - also while other people put notices up.
//   - Stages 2 and 3 follow. The runner shows them when you get there.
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

func (b *Board) list(w http.ResponseWriter, r *http.Request) {
	b.mu.Lock()
	notices := make([]Notice, 0, len(b.notices))
	for _, n := range slices.Backward(b.notices) {
		notices = append(notices, n)
	}
	b.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{"notices": notices})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // it fails only when the visitor has gone
}
