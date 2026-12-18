// A site has one layout and many pages. The layout leaves holes with
// {{block "title" .}}default{{end}}, and a page fills a hole by defining a
// template of the same name with {{define "title"}}...{{end}}.
//
// A *template.Template is not one template but a set of named templates
// that can call each other. Each name exists once in a set: define it
// again and the new body replaces the old one. Parse adds to the set it
// is called on and hands back that same set, so two pages parsed into one
// set are really one set. If a set must stay as it is, it has to be
// copied first, and *template.Template has a method for that.
//
// Done when: Render draws every page inside the layout with its own title
// and content, whatever order the pages are parsed in, and no two pages
// share one *Template.
package layoutblocks

import (
	"html/template"
	"io"
)

const layout = `<!doctype html>
<title>{{block "title" .}}Notes{{end}}</title>
<main>{{block "content" .}}{{end}}</main>
`

var pageSources = map[string]string{
	"home":  `{{define "title"}}Home{{end}}{{define "content"}}<h1>Your notes</h1>{{end}}`,
	"about": `{{define "title"}}About{{end}}{{define "content"}}<h1>About this app</h1>{{end}}`,
}

var pages = parsePages()

func parsePages() map[string]*template.Template {
	base := template.Must(template.New("layout").Parse(layout))
	out := make(map[string]*template.Template)
	for name, src := range pageSources {
		out[name] = template.Must(template.Must(base.Clone()).Parse(src))
	}
	return out
}

// Render writes the named page inside the layout.
func Render(w io.Writer, page string) error {
	return pages[page].ExecuteTemplate(w, "layout", nil)
}
