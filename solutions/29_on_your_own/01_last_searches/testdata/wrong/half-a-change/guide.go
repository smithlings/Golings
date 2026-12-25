// Wrong: a visit without a word does not wait for the lock, and sees a list that is half changed.

package guide

import (
	"bytes"
	"html/template"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
)

// Place is a shop or an office in the town.
type Place struct {
	Name   string
	Street string
}

// kept is how many searches the page shows.
const kept = 5

// Guide is the search page. Use New to make one.
type Guide struct {
	places []Place // never changes, so everybody can read it

	mu   sync.Mutex
	last [kept]atomic.Pointer[string] // changed with mu, the newest first
}

// New returns the page for these places.
func New(places []Place) *Guide {
	return &Guide{places: places}
}

var page = template.Must(template.New("page").Parse(`<!doctype html>
<title>Town guide</title>
<form><input name="q" value="{{.Query}}"><button>Search</button></form>
{{if .Query}}<h2>Results</h2>
<ul>
{{range .Found}}<li>{{.Name}}, {{.Street}}</li>
{{else}}<li>Nothing found</li>
{{end}}</ul>
{{end}}<h2>Last searches</h2>
<ol>
{{range .Last}}<li>{{.}}</li>
{{end}}</ol>
`))

func (g *Guide) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	data := struct {
		Query string
		Found []Place
		Last  []string
	}{Query: query, Found: g.search(query), Last: g.remember(query)}

	var body bytes.Buffer
	if err := page.Execute(&body, data); err != nil {
		http.Error(w, "the page could not be built", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	body.WriteTo(w)
}

// search returns the places that have query in their name.
func (g *Guide) search(query string) []Place {
	var found []Place
	for _, p := range g.places {
		if strings.Contains(strings.ToLower(p.Name), strings.ToLower(query)) {
			found = append(found, p)
		}
	}
	return found
}

// remember puts query on the list, unless it is empty, and returns a copy for the
// page. Both happen under one lock, so no other search comes in between. The copy
// lets the page be built after the lock is free.
func (g *Guide) remember(query string) []string {
	if query != "" {
		g.mu.Lock()
		defer g.mu.Unlock()
		for i := kept - 1; i > 0; i-- {
			g.last[i].Store(g.last[i-1].Load())
		}
		g.last[0].Store(&query)
	}
	var out []string
	for i := range g.last {
		if q := g.last[i].Load(); q != nil {
			out = append(out, *q)
		}
	}
	return out
}
