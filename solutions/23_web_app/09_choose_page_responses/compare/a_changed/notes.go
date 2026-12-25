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

// page is what a handler decides: a status, a template and its data, or a
// redirect, and any cookies to set. serve does the writing.
type page struct {
	status   int
	tmpl     *template.Template
	data     any
	redirect string
	cookies  []*http.Cookie
}

func serve(h func(r *http.Request) page) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := h(r)
		for _, c := range p.cookies {
			http.SetCookie(w, c)
		}
		if p.redirect != "" {
			http.Redirect(w, r, p.redirect, http.StatusSeeOther)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(p.status)
		if err := p.tmpl.Execute(w, p.data); err != nil {
			slog.ErrorContext(r.Context(), "render page", "template", p.tmpl.Name(), "err", err)
		}
	}
}

type App struct {
	mu    sync.Mutex
	notes []string
}

func NewApp(notes ...string) *App { return &App{notes: notes} }

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", serve(a.list))
	mux.HandleFunc("POST /notes", serve(a.add))
	mux.HandleFunc("GET /notes/{id}", serve(a.show))
	return mux
}

func (a *App) list(r *http.Request) page {
	a.mu.Lock()
	defer a.mu.Unlock()
	return page{status: http.StatusOK, tmpl: listPage, data: listView{Notes: a.notes}}
}

func (a *App) add(r *http.Request) page {
	text := strings.TrimSpace(r.PostFormValue("text"))
	a.mu.Lock()
	defer a.mu.Unlock()
	if text == "" {
		return page{
			status: http.StatusUnprocessableEntity,
			tmpl:   listPage,
			data:   listView{Notes: a.notes, Error: "write something first"},
		}
	}
	a.notes = append(a.notes, text)
	return page{
		redirect: fmt.Sprintf("/notes/%d", len(a.notes)),
		cookies:  []*http.Cookie{{Name: "flash", Value: "added", Path: "/", HttpOnly: true}},
	}
}

func (a *App) show(r *http.Request) page {
	a.mu.Lock()
	defer a.mu.Unlock()
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > len(a.notes) {
		return page{status: http.StatusNotFound, tmpl: missingPage, data: r.PathValue("id")}
	}
	return page{status: http.StatusOK, tmpl: showPage, data: a.notes[id-1]}
}
