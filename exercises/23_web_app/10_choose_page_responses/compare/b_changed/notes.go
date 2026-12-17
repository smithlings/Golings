package notepages

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

var (
	listPage    = template.Must(template.New("list").Parse(`<ul>{{range .Notes}}<li>{{.}}</li>{{end}}</ul>{{with .Error}}<p class="error">{{.}}</p>{{end}}`))
	showPage    = template.Must(template.New("show").Parse(`<h1>Note</h1><p>{{.}}</p>`))
	missingPage = template.Must(template.New("missing").Parse(`<h1>Not found</h1><p>There is no note {{.}}.</p>`))
)

type listView struct {
	Notes []string
	Error string
}

// render writes a page with the given status. The status goes first: the
// first write to w sends it.
func render(w http.ResponseWriter, r *http.Request, status int, t *template.Template, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := t.Execute(w, data); err != nil {
		slog.ErrorContext(r.Context(), "render page", "template", t.Name(), "err", err)
	}
}

type App struct {
	mu    sync.Mutex
	notes []string
}

func NewApp(notes ...string) *App { return &App{notes: notes} }

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", a.list)
	mux.HandleFunc("POST /notes", a.add)
	mux.HandleFunc("GET /notes/{id}", a.show)
	return mux
}

func (a *App) list(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	render(w, r, http.StatusOK, listPage, listView{Notes: a.notes})
}

func (a *App) add(w http.ResponseWriter, r *http.Request) {
	text := strings.TrimSpace(r.PostFormValue("text"))
	a.mu.Lock()
	defer a.mu.Unlock()
	if text == "" {
		render(w, r, http.StatusUnprocessableEntity, listPage,
			listView{Notes: a.notes, Error: "write something first"})
		return
	}
	a.notes = append(a.notes, text)
	http.SetCookie(w, &http.Cookie{Name: "flash", Value: "added", Path: "/", HttpOnly: true})
	http.Redirect(w, r, fmt.Sprintf("/notes/%d", len(a.notes)), http.StatusSeeOther)
}

func (a *App) show(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > len(a.notes) {
		render(w, r, http.StatusNotFound, missingPage, r.PathValue("id"))
		return
	}
	render(w, r, http.StatusOK, showPage, a.notes[id-1])
}
