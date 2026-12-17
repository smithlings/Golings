// I AM NOT DONE

// Go has two template packages with the same API. text/template writes
// values exactly as given. html/template knows it is writing HTML and
// escapes every value for where it lands: element text, attributes, URLs,
// inline JavaScript. A comment body of <script>...</script> becomes
// harmless &lt;script&gt; text.
//
// Any template that produces HTML from data a user typed must use
// html/template. Do not escape by hand, and do not wrap user input in
// template.HTML, which tells the package "this is already safe".
//
// Ask yourself: Where would a user-typed value be escaped differently in
// text/template?
//
// Done when: Render writes a Comment as the article HTML, with any markup in
// the body escaped as text (&lt;script&gt;), never as raw HTML.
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
