package notepages

import (
	"html/template"
	"log/slog"
	"net/http"
	"strconv"
)

var (
	listPage    = template.Must(template.New("list").Parse(`<ul>{{range .}}<li>{{.}}</li>{{end}}</ul>`))
	showPage    = template.Must(template.New("show").Parse(`<h1>Note</h1><p>{{.}}</p>`))
	missingPage = template.Must(template.New("missing").Parse(`<h1>Not found</h1><p>There is no note {{.}}.</p>`))
)

// page is what a handler decides: a status, a template and its data.
// serve does the writing.
type page struct {
	status int
	tmpl   *template.Template
	data   any
}

func serve(h func(r *http.Request) page) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p := h(r)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(p.status)
		if err := p.tmpl.Execute(w, p.data); err != nil {
			slog.ErrorContext(r.Context(), "render page", "template", p.tmpl.Name(), "err", err)
		}
	}
}

type App struct {
	notes []string
}

func NewApp(notes ...string) *App { return &App{notes: notes} }

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", serve(a.list))
	mux.HandleFunc("GET /notes/{id}", serve(a.show))
	return mux
}

func (a *App) list(r *http.Request) page {
	return page{http.StatusOK, listPage, a.notes}
}

func (a *App) show(r *http.Request) page {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 || id > len(a.notes) {
		return page{http.StatusNotFound, missingPage, r.PathValue("id")}
	}
	return page{http.StatusOK, showPage, a.notes[id-1]}
}
