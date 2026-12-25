// Sound: one goroutine owns the list, and the requests talk to it.

package guide

import (
	"bytes"
	"html/template"
	"net/http"
	"strings"
)

// Place is a shop or an office in the town.
type Place struct {
	Name   string
	Street string
}

// Guide is the search page. Use New to make one.
type Guide struct {
	places   []Place
	searches chan search
}

// New returns the page for these places.
func New(places []Place) *Guide {
	g := &Guide{places: places, searches: make(chan search)}
	go g.keep()
	return g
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

type search struct {
	query string
	last  chan []string
}

// keep owns the list. It is the only goroutine that sees it, and it makes a new
// slice each time, so the ones it gave away never change.
func (g *Guide) keep() {
	var last []string
	for s := range g.searches {
		if s.query != "" {
			last = append([]string{s.query}, last[:min(len(last), 4)]...)
		}
		s.last <- last
	}
}

func (g *Guide) remember(query string) []string {
	s := search{query, make(chan []string, 1)}
	g.searches <- s
	return <-s.last
}
