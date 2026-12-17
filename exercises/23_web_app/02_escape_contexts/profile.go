// I AM NOT DONE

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
// Done when: Render shows every field of a Profile as harmless text,
// whatever the user typed: a javascript: website becomes #ZgotmplZ, the bio
// is not raw HTML and the name stays inside its title attribute. An ordinary
// profile looks the same as before.
package escapecontexts

import (
	"html/template"
	"io"
)

var profile = template.Must(template.New("profile").Parse(
	`<h1 title="{{.Name}}">{{.Name}}</h1>
<a href="{{.Website}}">website</a>
<p>{{.Bio}}</p>
`))

// Profile is what a user typed into the settings form.
type Profile struct {
	Name    string
	Website string
	Bio     string
}

// Render writes a user's public profile page.
func Render(w io.Writer, p Profile) error {
	view := struct {
		Name    string
		Website template.URL
		Bio     template.HTML
	}{
		Name:    p.Name,
		Website: template.URL(p.Website),
		Bio:     template.HTML(p.Bio),
	}
	return profile.Execute(w, view)
}
