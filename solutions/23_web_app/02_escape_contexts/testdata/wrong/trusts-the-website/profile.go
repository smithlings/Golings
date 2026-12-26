// Wrong: the bio is safe, and the link still runs script.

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
	return profile.Execute(w, struct {
		Profile
		Website template.URL
	}{p, template.URL(p.Website)})
}
