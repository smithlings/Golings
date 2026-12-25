// A landing page is rendered from an html/template that is expensive to
// parse, so the handler parses it the first time a request needs it and
// keeps it. After a traffic spike the logs show the template being parsed
// several times, and the race detector complains about the handler.
//
// Done when: Handler answers every request with "<h1>Hello, NAME</h1>"
// for the name query parameter (HTML-escaped), and the template is parsed
// exactly once, however many requests arrive at the same time. Parses
// counts the parses.
package landing

import (
	"html/template"
	"net/http"
	"runtime"
	"sync"
)

// Parses counts how many times the template was parsed.
var Parses int

var page = sync.OnceValue(func() *template.Template {
	Parses++
	runtime.Gosched() // parsing takes a while on a real page
	return template.Must(template.New("landing").Parse("<h1>Hello, {{.}}</h1>"))
})

// Handler serves the landing page.
func Handler(w http.ResponseWriter, r *http.Request) {
	if err := page().Execute(w, r.URL.Query().Get("name")); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
