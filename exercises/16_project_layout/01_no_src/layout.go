// I AM NOT DONE

// Before modules (Go 1.11), all Go code lived in one GOPATH workspace with
// a src/ folder, and that habit, plus Java's src/main/java, still shows up
// in new projects. In a module the directory holding go.mod is the source
// root, and every directory below it is a package whose import path is the
// module path plus the directory.
//
//	go.mod             module github.com/acme/todo
//	main.go            package main: `go run .` and `go install` work
//	todo/todo.go       import "github.com/acme/todo/todo"
//
// See https://go.dev/doc/modules/layout and this chapter's README.
//
// Ask yourself: What does go run . need to find, and where does it look?
//
// Done when: testdata/project has no src/, its main package is at the project
// root, go vet ./... is clean, and go run . prints the two todos.
package nosrc
