package feedback

import (
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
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

type row struct{ Text, At, Age string }

var listPage = template.Must(template.New("list").Parse(`<ul>{{range .}}<li>{{.Text}} ({{.At}}, {{.Age}})</li>{{end}}</ul>`))

func NewApp(s *Store, now func() time.Time, log *slog.Logger) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /feedback", listFeedback(s, now, log))
	mux.HandleFunc("POST /feedback", addFeedback(s, now, log))
	mux.HandleFunc("GET /feedback/count", countFeedback(s, log))
	return mux
}

func listFeedback(s *Store, now func() time.Time, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var rows []row
		for _, m := range s.All() {
			age := int(now().Sub(m.At) / time.Minute)
			rows = append(rows, row{m.Text, m.At.UTC().Format("2006-01-02 15:04"), strconv.Itoa(age) + " min ago"})
		}
		log.InfoContext(r.Context(), "feedback listed", "n", len(rows))
		if err := listPage.Execute(w, rows); err != nil {
			slog.ErrorContext(r.Context(), "render list", "err", err)
		}
	}
}

func addFeedback(s *Store, now func() time.Time, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if text := strings.TrimSpace(r.PostFormValue("text")); text != "" {
			s.Add(text, now())
			log.InfoContext(r.Context(), "feedback added", "n", len(s.All()))
		}
		http.Redirect(w, r, "/feedback", http.StatusSeeOther)
	}
}

func countFeedback(s *Store, log *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		n := len(s.All())
		log.InfoContext(r.Context(), "feedback counted", "n", n)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(strconv.Itoa(n)))
	}
}
