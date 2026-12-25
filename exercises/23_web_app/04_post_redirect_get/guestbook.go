// I AM NOT DONE

// If a POST handler writes the page itself, the browser's address bar
// still points at the POST. Reload, and the browser sends the form again:
// a second entry, a second order. Post/Redirect/Get avoids that. A POST
// that succeeds answers with a redirect, and the browser loads the result
// with a GET, which is safe to repeat.
//
// The redirect status matters. 303 See Other tells the browser to follow
// with a GET. 307 and 308 repeat the POST at the new address, and 302 is
// treated differently by different clients.
//
// A form that fails validation is not a success. It shows the form again
// with its error, as in the last exercise, and does not redirect.
//
// Done when: after a Guestbook saves an entry the browser ends up at GET /,
// so a reload cannot post it again (the POST answers 303 See Other to /),
// and an empty entry gets 422 and the form with its error.
package postredirectget

import (
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"sync"
)

var page = template.Must(template.New("guestbook").Parse(`<ul>
{{range .Entries}}<li>{{.}}</li>
{{end}}</ul>
<form method="post" action="/entries"><input name="text">{{with .Error}}<p class="error">{{.}}</p>{{end}}<button>Sign</button></form>
`))

type Guestbook struct {
	mu      sync.Mutex
	entries []string
}

func (g *Guestbook) render(w http.ResponseWriter, status int, errMsg string) {
	g.mu.Lock()
	data := struct {
		Entries []string
		Error   string
	}{append([]string(nil), g.entries...), errMsg}
	g.mu.Unlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := page.Execute(w, data); err != nil {
		slog.Error("render page", "err", err)
	}
}

func (g *Guestbook) Routes() http.Handler {
	mux := http.NewServeMux()
	// {$} is the end of the path. Without it, GET / would match every path.
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		g.render(w, http.StatusOK, "")
	})
	mux.HandleFunc("POST /entries", func(w http.ResponseWriter, r *http.Request) {
		text := strings.TrimSpace(r.PostFormValue("text"))
		if text == "" {
			g.render(w, http.StatusUnprocessableEntity, "write something first")
			return
		}
		g.mu.Lock()
		g.entries = append(g.entries, text)
		g.mu.Unlock()
		g.render(w, http.StatusOK, "")
	})
	return mux
}
