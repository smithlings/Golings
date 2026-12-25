// I AM NOT DONE

// A Go binary is usually shipped alone, without the files that sat next to
// the source. Reading "templates/welcome.txt" at run time works when the
// program runs from the package directory and fails anywhere else.
//
// Since Go 1.16 the embed package lets a build compile files into the
// binary, so nothing is read from disk at run time. A single file fits a
// string or []byte; an embed.FS holds many files. A template that never
// changes can be parsed once, at package level. {{.Name}} in a template
// is the field Name of the value it renders; go doc text/template has the rest.
//
// Done when: Welcome renders templates/welcome.txt for a Student even when
// the program runs from a different directory.
package embed

import (
	"os"
	"strings"
	"text/template"
)

type Student struct {
	Name  string
	First string
}

func Welcome(s Student) (string, error) {
	text, err := os.ReadFile("templates/welcome.txt")
	if err != nil {
		return "", err
	}
	tmpl, err := template.New("welcome").Parse(string(text))
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := tmpl.Execute(&b, s); err != nil {
		return "", err
	}
	return b.String(), nil
}
