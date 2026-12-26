// Wrong: a list of bad tags is never complete: an img runs script too.

package escapecontexts

import (
	"html/template"
	"io"
	"strings"
)

var profile = template.Must(template.New("profile").Parse(
	`<h1 title="{{.Name}}">{{.Name}}</h1>
<a href="{{.Website}}">website</a>
<p>{{range $i, $line := .BioLines}}{{if $i}}<br>{{end}}{{$line}}{{end}}</p>
`))

// Profile is what a user typed into the settings form.
type Profile struct {
	Name    string
	Website string
	Bio     string
}

// BioLines returns the bio line by line. The template writes the <br> between
// them, so no text of the user has to be trusted.
func (p Profile) BioLines() []string {
	return strings.Split(p.Bio, "\n")
}

// Render writes a user's public profile page.
func Render(w io.Writer, p Profile) error {
	view := struct {
		Name, Website string
		Bio           template.HTML
	}{p.Name, p.Website, template.HTML(strings.ReplaceAll(strings.ReplaceAll(p.Bio, "<script>", ""), "\n", "<br>"))}
	return page.Execute(w, view)
}
