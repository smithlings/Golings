package notesapp

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
	"time"
)

// pageNames are the pages in templates/. Each one defines the blocks
// that templates/layout.html leaves open.
var pageNames = []string{"index", "note", "login"}

// funcs are the helpers the templates may call.
var funcs = template.FuncMap{
	"date":       func(t time.Time) string { return t.Format("2 Jan 2006") },
	"paragraphs": paragraphs,
}

// paragraphs lays out a note body as HTML. A blank line starts a new
// paragraph and a single line break stays a line break, the way people
// expect a textarea to come back.
func paragraphs(body string) template.HTML {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	var b strings.Builder
	for p := range strings.SplitSeq(body, "\n\n") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		p = template.HTMLEscapeString(p)
		b.WriteString("<p>")
		b.WriteString(strings.ReplaceAll(p, "\n", "<br>\n"))
		b.WriteString("</p>\n")
	}
	return template.HTML(b.String())
}

// Pages holds one template set per page, each a copy of the layout with
// that page's blocks filled in.
type Pages struct {
	byName map[string]*template.Template
}

// ParsePages parses the layout once and gives each page its own copy.
func ParsePages(fsys fs.FS) (*Pages, error) {
	layout, err := template.New("layout.html").Funcs(funcs).ParseFS(fsys, "templates/layout.html")
	if err != nil {
		return nil, fmt.Errorf("parse layout: %w", err)
	}
	p := &Pages{byName: make(map[string]*template.Template)}
	for _, name := range pageNames {
		t, err := layout.Clone()
		if err != nil {
			return nil, fmt.Errorf("clone layout for %s: %w", name, err)
		}
		if _, err := t.ParseFS(fsys, "templates/"+name+".html"); err != nil {
			return nil, fmt.Errorf("parse %s: %w", name, err)
		}
		p.byName[name] = t
	}
	return p, nil
}

// Render writes the named page with the given status. It renders into a
// buffer first, so a template error becomes a clean 500 instead of half
// a page. The error it returns is for the log; the response is already
// written.
func (p *Pages) Render(w http.ResponseWriter, status int, name string, data any) error {
	var buf bytes.Buffer
	err := fmt.Errorf("no page %q", name)
	if t, ok := p.byName[name]; ok {
		err = t.ExecuteTemplate(&buf, "layout.html", data)
	}
	if err != nil {
		http.Error(w, "could not render the page", http.StatusInternalServerError)
		return fmt.Errorf("render %s: %w", name, err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, err = buf.WriteTo(w)
	return err
}
