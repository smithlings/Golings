// Wrong: a <br> that the user typed becomes a real one.

package escapecontexts

import (
	"html/template"
	"io"
	"strings"
)

var profile = template.Must(template.New("profile").Parse(
	`<h1 title="{{.Name}}">{{.Name}}</h1>
<a href="{{.Website}}">website</a>
<p>{{.BioHTML}}</p>
`))

// Profile is what a user typed into the settings form.
type Profile struct {
	Name    string
	Website string
	Bio     string
}

// BioHTML returns the bio with a <br> for each line break.
func (p Profile) BioHTML() template.HTML {
	text := template.HTMLEscapeString(strings.ReplaceAll(p.Bio, "\n", "<br>"))
	return template.HTML(strings.ReplaceAll(text, "&lt;br&gt;", "<br>"))
}

// Render writes a user's public profile page.
func Render(w io.Writer, p Profile) error {
	return profile.Execute(w, p)
}
