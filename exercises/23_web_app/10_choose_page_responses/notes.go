// I AM NOT DONE

// A response has three parts in a fixed order: the status line, the
// headers, then the body. The first write to the ResponseWriter sends the
// status line, and if nobody called WriteHeader before it, the status is
// 200. Calling WriteHeader after the body has started changes nothing: the
// client has already been told 200.
//
// So a handler that renders an error page must choose the status first and
// write the page second.
//
// Done when: an app from NewApp answers GET /notes/{id} for a note that
// does not exist with 404 and the "There is no note" page, and the notes
// that do exist still get 200.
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

type App struct {
	notes []string
}

func NewApp(notes ...string) *App { return &App{notes: notes} }

func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := listPage.Execute(w, a.notes); err != nil {
			slog.ErrorContext(r.Context(), "render list", "err", err)
		}
	})
	mux.HandleFunc("GET /notes/{id}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil || id < 1 || id > len(a.notes) {
			if err := missingPage.Execute(w, r.PathValue("id")); err != nil {
				slog.ErrorContext(r.Context(), "render missing", "err", err)
			}
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if err := showPage.Execute(w, a.notes[id-1]); err != nil {
			slog.ErrorContext(r.Context(), "render show", "err", err)
		}
	})
	return mux
}
