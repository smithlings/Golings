// Guide is the web page of a small town. Visitors type a word and get the
// shops and offices that fit. The page works. Now the town hall writes:
//
//	Please show the last five searches at the bottom of the page. Then
//	people see what others are looking for.
//
// The page is open to the whole town, and on a market day hundreds of people
// use it. What it shows has to be right on such a day as well.
//
// Read guide.go, answer the question in PREDICT.md, and then make the change.
//
// Ask yourself: Would you show your page to the whole town tomorrow?
//
// Done when:
//
//   - Below the results, under the heading <h2>Last searches</h2>, each of the
//     last five searches is an item <li>...</li>, with the newest first.
//   - A page that answers a search has that search as its first item, and
//     after it the ones that came directly before.
//   - Every search is on the list exactly once, as it was typed, but without
//     spaces around it. Somebody who searches for the same word again makes a
//     new search.
//   - Opening the page without a word, or with nothing but spaces, is no search.
//     The list is there too, and has no items as long as nobody has searched.
//   - A visitor with a slow connection keeps nobody else waiting.
//   - The page runs for months, and keeps no more than it needs.
//   - Two guides, such as those of two towns, have a list each.
//   - The rest of the page stays as it is, and so do Guide, Place and New for
//     the code that uses them.
package guide

import (
	"bytes"
	"html/template"
	"net/http"
	"slices"
	"strings"
	"sync"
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
	last []string // guarded by mu, the newest first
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
	g.mu.Lock()
	defer g.mu.Unlock()
	if query != "" {
		g.last = slices.Insert(g.last, 0, query)
		g.last = g.last[:min(len(g.last), kept)]
	}
	return slices.Clone(g.last)
}
