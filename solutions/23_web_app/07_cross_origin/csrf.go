// Cross-site request forgery: a page on evil.invalid holds a form that
// posts to your app, and the victim's browser sends it with their session
// cookie. Browsers label every request with where it came from, in the
// Sec-Fetch-Site header (older ones send at least Origin). Since Go 1.25,
// net/http can read those headers and reject cross-origin
// requests with 403, with no tokens in your forms. Origins you trust, such
// as your own admin site, can be allowed.
//
// The check lets GET, HEAD and OPTIONS through, because those methods are
// meant to change nothing. A link or an <img src> on another site can make
// the browser send a GET, so a GET handler that changes data is open to
// CSRF whatever middleware sits in front of it.
//
// Done when:
//
//   - The tests build an App and use Routes.
//   - A form on another site, or an old browser that sends only a foreign
//     Origin, gets 403 and deletes nothing.
//   - Same-origin forms, curl and the admin site can delete.
//   - A GET deletes nothing.
//   - GET /notes gives each note a <form> with method post and action
//     /notes/NAME/delete.
package crossorigin

import (
	"fmt"
	"html/template"
	"net/http"
	"slices"
	"sync"
)

// adminOrigin is a separate admin site that may post to this app.
const adminOrigin = "https://admin.example.com"

var page = template.Must(template.New("notes").Parse(`<ul>
{{range .}}<li>{{.}} <form method="post" action="/notes/{{.}}/delete"><button>delete</button></form></li>
{{end}}</ul>
`))

type App struct {
	mu    sync.Mutex
	notes []string
}

func (a *App) Routes() (http.Handler, error) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /notes", a.list)
	mux.HandleFunc("POST /notes/{name}/delete", a.remove)

	cop := http.NewCrossOriginProtection()
	if err := cop.AddTrustedOrigin(adminOrigin); err != nil {
		return nil, fmt.Errorf("trust %s: %w", adminOrigin, err)
	}
	return cop.Handler(mux), nil
}

func (a *App) list(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	notes := slices.Clone(a.notes)
	a.mu.Unlock()
	if err := page.Execute(w, notes); err != nil {
		http.Error(w, fmt.Sprintf("render: %v", err), http.StatusInternalServerError)
	}
}

func (a *App) remove(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	a.notes = slices.DeleteFunc(a.notes, func(n string) bool { return n == r.PathValue("name") })
	a.mu.Unlock()
	http.Redirect(w, r, "/notes", http.StatusSeeOther)
}
