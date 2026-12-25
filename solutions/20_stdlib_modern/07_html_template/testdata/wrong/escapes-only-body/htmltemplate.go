// Wrong: escapes the body by hand and forgets the two places the author lands in.

package htmltemplate

import (
	"html"
	"io"
	"text/template"
)

var comment = template.Must(template.New("comment").Parse(
	`<article><a href="/users/{{.Author}}">{{.Author}}</a><p>{{.Body}}</p></article>`))

type Comment struct {
	Author string
	Body   string
}

func Render(w io.Writer, c Comment) error {
	c.Body = html.EscapeString(c.Body)
	return comment.Execute(w, c)
}
