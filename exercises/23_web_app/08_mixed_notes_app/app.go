// I AM NOT DONE

// A small notes app, built from the whole chapter: a layout with one page
// per template, sessions kept on the server, Post/Redirect/Get, forms that
// come back with their errors, cross-origin protection, and a SQLite store
// (chapter 19) held in an App struct. The files split the work the way a
// real app would: app.go wires it together, handlers.go answers requests,
// session.go knows who is signed in, store.go talks to the database, and
// render.go turns templates into pages.
//
// Most of it is correct. One test fails, and the page the failure talks
// about is not necessarily where the mistake is. Read the failure, decide
// which layer could produce that output, and check your guess before you
// change anything.
//
// Done when: every test in app_test.go, which builds the app with NewApp,
// passes, unchanged, and the fix sits where the cause is, so nothing else in
// the app behaves differently.
package notesapp

import (
	"context"
	"database/sql"
	"embed"
	"net/http"
)

//go:embed templates
var templateFS embed.FS

//go:embed static
var staticFS embed.FS

// App holds what the handlers share. main builds one with NewApp and
// serves its Routes:
//
//	db, err := sql.Open("sqlite", "notes.db")
//	app, err := notesapp.NewApp(ctx, db, users)
//	http.ListenAndServe(":8080", app.Routes())
type App struct {
	store    *Store
	sessions *Sessions
	pages    *Pages
	users    map[string]string // user name to password; a real app stores hashes
}

// NewApp creates the database schema if it is missing and parses the
// templates. users maps each user name to its password.
func NewApp(ctx context.Context, db *sql.DB, users map[string]string) (*App, error) {
	store, err := NewStore(ctx, db)
	if err != nil {
		return nil, err
	}
	pages, err := ParsePages(templateFS)
	if err != nil {
		return nil, err
	}
	return &App{
		store:    store,
		sessions: NewSessions(),
		pages:    pages,
		users:    users,
	}, nil
}

// Routes returns the handler for the whole app. Every route that shows or
// changes notes needs a signed-in user, and the whole mux sits behind
// CrossOriginProtection so that another site cannot post to it.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.FileServerFS(staticFS))

	mux.HandleFunc("GET /login", a.loginForm)
	mux.HandleFunc("POST /login", a.login)
	mux.HandleFunc("POST /logout", a.logout)

	mux.Handle("GET /{$}", a.requireUser(a.index))
	mux.Handle("POST /notes", a.requireUser(a.create))
	mux.Handle("GET /notes/{id}", a.requireUser(a.show))
	mux.Handle("POST /notes/{id}/delete", a.requireUser(a.remove))

	return http.NewCrossOriginProtection().Handler(mux)
}
