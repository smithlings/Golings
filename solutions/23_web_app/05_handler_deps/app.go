// Handlers need things: a store, templates, a logger. Package-level
// variables are the quick way to share them, and they make every server
// in the process share one store. Two tests cannot run side by side, and
// a test cannot hand in a store with known data.
//
// A handler does not have to be a plain function. Anything with the
// signature func(http.ResponseWriter, *http.Request) will do, so the
// dependencies can travel with it instead of living in a global.
//
// Done when: an App from NewApp lists at GET /notes the notes of the store
// (from NewStore) passed to NewApp, and a note added to one App never shows
// up in another.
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

type App struct {
	store *Store
}

func NewApp(s *Store) *App {
	return &App{store: s}
}

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", a.listNotes)
	mux.HandleFunc("POST /notes", a.addNote)
	return mux
}

func (a *App) listNotes(w http.ResponseWriter, r *http.Request) {
	if err := listPage.Execute(w, a.store.All()); err != nil {
		slog.ErrorContext(r.Context(), "render listPage", "err", err)
	}
}

func (a *App) addNote(w http.ResponseWriter, r *http.Request) {
	if text := strings.TrimSpace(r.PostFormValue("text")); text != "" {
		a.store.Add(text)
	}
	http.Redirect(w, r, "/notes", http.StatusSeeOther)
}
