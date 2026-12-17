package feedback

import (
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Message struct {
	Text string
	At   time.Time
}

// Store keeps messages in memory. It is safe for concurrent use.
type Store struct {
	mu   sync.Mutex
	msgs []Message
}

func NewStore() *Store { return &Store{} }

func (s *Store) Add(text string, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.msgs = append(s.msgs, Message{text, at})
}

func (s *Store) All() []Message {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Message(nil), s.msgs...)
}

type row struct{ Text, At string }

var listPage = template.Must(template.New("list").Parse(`<ul>{{range .}}<li>{{.Text}} ({{.At}})</li>{{end}}</ul>`))

// app holds what the handlers share.
type app struct {
	store *Store
	now   func() time.Time
}

func NewApp(s *Store, now func() time.Time) http.Handler {
	a := &app{store: s, now: now}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /feedback", a.list)
	mux.HandleFunc("POST /feedback", a.add)
	return mux
}

func (a *app) list(w http.ResponseWriter, r *http.Request) {
	var rows []row
	for _, m := range a.store.All() {
		rows = append(rows, row{m.Text, m.At.UTC().Format("2006-01-02 15:04")})
	}
	if err := listPage.Execute(w, rows); err != nil {
		slog.ErrorContext(r.Context(), "render list", "err", err)
	}
}

func (a *app) add(w http.ResponseWriter, r *http.Request) {
	if text := strings.TrimSpace(r.PostFormValue("text")); text != "" {
		a.store.Add(text, a.now())
	}
	http.Redirect(w, r, "/feedback", http.StatusSeeOther)
}
