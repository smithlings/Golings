// I AM NOT DONE

// Go has two template packages with the same API. One writes values
// exactly as given. The other knows it is writing HTML and escapes every
// value for where it lands: element text, attributes, URLs, inline
// JavaScript. A comment body of <script>...</script> becomes
// harmless &lt;script&gt; text.
//
// Escaping by hand is easy to get wrong for one of those places, and
// template.HTML tells the package "this is already safe", so neither is a
// fix for user input.
//
// Ask yourself: Which places in this template does a user-typed value land,
// and does each need the same escaping?
//
// Done when: Render writes a Comment as the article HTML, with any markup in
// the body escaped as text (&lt;script&gt;), never as raw HTML, and an author
// name that cannot add an attribute or an element either.
package htmltemplate

import (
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
	return comment.Execute(w, c)
}
