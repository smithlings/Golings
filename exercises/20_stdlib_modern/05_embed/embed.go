// I AM NOT DONE

// A Go binary is usually shipped alone, without the files that sat next to
// the source. Reading "templates/welcome.txt" at run time works when the
// program runs from the package directory and fails anywhere else.
//
// //go:embed (Go 1.16) compiles files into the binary. The directive goes
// on the line right above a package-level variable of type string, []byte
// or embed.FS, and the path is relative to the source file:
//
//	import "embed"
//
//	//go:embed static/*.css
//	var styles embed.FS
//
// A single file fits a string or []byte; embed.FS with template.ParseFS
// suits many files. A template that never changes can be parsed once, at
// package level.
//
// Ask yourself: What breaks if the program reads the file at run time from
// another directory?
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
