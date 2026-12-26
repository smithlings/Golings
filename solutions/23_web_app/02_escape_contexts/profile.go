// html/template escapes each value for the place it lands. In element text
// < becomes &lt;. Inside an attribute the quotes are escaped too. In an
// href it also checks the scheme: a URL such as javascript:alert(1) is
// replaced with #ZgotmplZ, a marker that does nothing when clicked.
//
// A few named types switch that off: template.HTML, template.URL,
// template.JS and template.CSS. A value of one of these types is a promise
// from the programmer that it is already safe for its context, and the
// package writes it out unchecked. The promise holds for text written in
// the source. It cannot hold for anything a user typed, because the type
// changes what the package does, not what the text contains.
//
// Somebody used these types here for a reason: users want the line breaks in
// their bio to show, and without template.HTML the page showed the letters
// <br>. Keep the line breaks, and close the hole.
//
// Done when:
//
//   - Render shows every field of a Profile as harmless text, whatever the
//     user typed. A tag that a user types into the bio shows up as text.
//   - A javascript: website becomes #ZgotmplZ, also when it is written as
//     JavaScript:, and the name stays inside its title attribute.
//   - Each line break in the bio becomes one <br>, also in a hostile bio. A <br>
//     that the user typed shows up as text.
//   - An ordinary profile looks the same as before.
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
	return profile.Execute(w, p)
}
