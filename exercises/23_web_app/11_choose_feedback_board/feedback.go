// I AM NOT DONE

// Code that reads the clock directly cannot be tested: the output changes
// every minute. Time is a dependency like a store: the app is handed a
// function that returns "now", main passes time.Now, and a test passes a
// function that always says the same moment.
//
// This app already takes such a function in NewApp, and its output still
// follows the machine's clock.
//
// Done when: a message posted to the app from NewApp (with a store from
// NewStore) is stamped with the time from the clock passed to NewApp, and
// the list shows it as "2006-01-02 15:04" in UTC.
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

func NewApp(s *Store, now func() time.Time) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /feedback", func(w http.ResponseWriter, r *http.Request) {
		var rows []row
		for _, m := range s.All() {
			rows = append(rows, row{m.Text, m.At.UTC().Format("2006-01-02 15:04")})
		}
		if err := listPage.Execute(w, rows); err != nil {
			slog.ErrorContext(r.Context(), "render list", "err", err)
		}
	})
	mux.HandleFunc("POST /feedback", func(w http.ResponseWriter, r *http.Request) {
		if text := strings.TrimSpace(r.PostFormValue("text")); text != "" {
			s.Add(text, time.Now())
		}
		http.Redirect(w, r, "/feedback", http.StatusSeeOther)
	})
	return mux
}
