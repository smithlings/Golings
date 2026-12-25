// I AM NOT DONE

// A directory is one package, and a main package is one binary. Two
// commands cannot share a directory, because two func main in one package
// is a compile error. The convention is one directory per command under cmd/,
// named after the binary it builds. The code they share goes in internal/. Only
// packages whose import path begins with the path of this module can import it.
// `go build ./cmd/<name>` builds one command, and `go install ./cmd/...`
// installs all of them.
//
// Keep each main.go short. It parses flags, builds what the program needs
// and calls into packages.
//
// Done when: testdata/project has no package at its root, the CLI is package
// main in cmd/todo and the server in cmd/todo-server, both use package store
// in internal/store, go vet ./... is clean, and go run ./cmd/todo prints the
// two todos.
package twobinaries
