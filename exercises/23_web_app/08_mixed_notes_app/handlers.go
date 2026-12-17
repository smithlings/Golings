package notesapp

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"
)

const maxTitle = 80

// indexView is the data for templates/index.html. Title, Body and Error
// are set when a new note was rejected, so the form shows what the user
// typed next to the error.
type indexView struct {
	User  string
	Notes []Note
	Title string
	Body  string
	Error string
}

type noteView struct {
	User string
	Note Note
}

type loginView struct {
	User  string // always empty: nobody is signed in on the login page
	Name  string
	Error string
}

func (a *App) index(w http.ResponseWriter, r *http.Request) {
	a.renderIndex(w, r, http.StatusOK, indexView{})
}

// renderIndex loads the user's notes into v and writes the index page.
func (a *App) renderIndex(w http.ResponseWriter, r *http.Request, status int, v indexView) {
	v.User = userFrom(r.Context())
	notes, err := a.store.List(r.Context(), v.User)
	if err != nil {
		a.serverError(w, r, "could not load your notes", err)
		return
	}
	v.Notes = notes
	a.render(w, r, status, "index", v)
}

func (a *App) create(w http.ResponseWriter, r *http.Request) {
	v := indexView{
		Title: strings.TrimSpace(r.PostFormValue("title")),
		Body:  strings.TrimSpace(r.PostFormValue("body")),
	}
	switch n := utf8.RuneCountInString(v.Title); {
	case n == 0:
		v.Error = "give the note a title"
	case n > maxTitle:
		v.Error = "keep the title to " + strconv.Itoa(maxTitle) + " characters"
	}
	if v.Error != "" {
		a.renderIndex(w, r, http.StatusUnprocessableEntity, v)
		return
	}
	note, err := a.store.Add(r.Context(), userFrom(r.Context()), v.Title, v.Body)
	if err != nil {
		a.serverError(w, r, "could not save the note", err)
		return
	}
	http.Redirect(w, r, "/notes/"+strconv.FormatInt(note.ID, 10), http.StatusSeeOther)
}

func (a *App) show(w http.ResponseWriter, r *http.Request) {
	user := userFrom(r.Context())
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	note, err := a.store.Get(r.Context(), user, id)
	if errors.Is(err, ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, r, "could not load the note", err)
		return
	}
	a.render(w, r, http.StatusOK, "note", noteView{User: user, Note: note})
}

func (a *App) remove(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	err = a.store.Delete(r.Context(), userFrom(r.Context()), id)
	if errors.Is(err, ErrNotFound) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		a.serverError(w, r, "could not delete the note", err)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) loginForm(w http.ResponseWriter, r *http.Request) {
	a.render(w, r, http.StatusOK, "login", loginView{})
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	name, password := r.PostFormValue("name"), r.PostFormValue("password")
	if want, ok := a.users[name]; !ok || password != want {
		a.render(w, r, http.StatusUnauthorized, "login", loginView{Name: name, Error: "wrong name or password"})
		return
	}
	a.sessions.Start(w, name)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	a.sessions.End(w, r)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func (a *App) render(w http.ResponseWriter, r *http.Request, status int, page string, data any) {
	if err := a.pages.Render(w, status, page, data); err != nil {
		slog.ErrorContext(r.Context(), "render page", "page", page, "err", err)
	}
}

func (a *App) serverError(w http.ResponseWriter, r *http.Request, msg string, err error) {
	slog.ErrorContext(r.Context(), msg, "err", err)
	http.Error(w, msg, http.StatusInternalServerError)
}
