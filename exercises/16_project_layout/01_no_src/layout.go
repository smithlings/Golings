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
// The official guide is https://go.dev/doc/modules/layout. Read
// exercises/16_project_layout/README.md for the whole chapter's rules.
//
// TODO, inside testdata/project:
//  1. Move src/main.go to the project root and src/todo/ to todo/.
//  2. Fix the import path in main.go, then delete the empty src/.
package nosrc
