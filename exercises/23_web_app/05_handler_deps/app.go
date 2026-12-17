// I AM NOT DONE

// Handlers need things: a store, templates, a logger. Package-level
// variables are the quick way to share them, and they make every server
// in the process share one store. Two tests cannot run side by side, and
// a test cannot hand in a store with known data.
//
// A handler does not have to be a plain function. Anything with the
// signature func(http.ResponseWriter, *http.Request) will do, and a method
// value such as a.list has that signature while carrying its receiver
// along. So the dependencies can live in a struct that main builds once,
// and each handler reaches them through the struct.
//
// TODO:
//  1. An App serves the notes of the store passed to NewApp.
//  2. Two Apps with different stores never see each other's notes, and no
//     package-level store is left.
package handlerdeps

import (
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"sync"
)

// Store keeps notes in memory. It is safe for concurrent use.
type Store struct {
	mu    sync.Mutex
	notes []string
}

func NewStore(notes ...string) *Store { return &Store{notes: notes} }

func (s *Store) Add(note string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.notes = append(s.notes, note)
}

func (s *Store) All() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.notes...)
}

var listPage = template.Must(template.New("list").Parse(`<ul>{{range .}}<li>{{.}}</li>{{end}}</ul>`))

var store = NewStore()

type App struct{}

func NewApp(s *Store) *App {
	return &App{}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", listNotes)
	mux.HandleFunc("POST /notes", addNote)
	return mux
}

func listNotes(w http.ResponseWriter, r *http.Request) {
	if err := listPage.Execute(w, store.All()); err != nil {
		slog.ErrorContext(r.Context(), "render listPage", "err", err)
	}
}

func addNote(w http.ResponseWriter, r *http.Request) {
	if text := strings.TrimSpace(r.PostFormValue("text")); text != "" {
		store.Add(text)
	}
	http.Redirect(w, r, "/notes", http.StatusSeeOther)
}
