// I AM NOT DONE

// A directory is one package, and a main package is one binary. Two
// commands cannot share a directory, because two func main in one package
// is a compile error. The convention is one directory per command under cmd/,
// named after the binary it builds, with the code they share in internal/:
//
//	cmd/api/main.go         go build ./cmd/api      -> api
//	cmd/worker/main.go      go install ./cmd/...    -> api, worker
//	internal/queue/         shared, and private to this module
//
// Keep each main.go short. It parses flags, builds what the program needs
// and calls into packages.
//
// Ask yourself: Why would two commands in one directory fail to build?
//
// Done when: testdata/project has no package at its root, the CLI is package
// main in cmd/todo and the server in cmd/todo-server, both use package store
// in internal/store, go vet ./... is clean, and go run ./cmd/todo prints the
// two todos.
package twobinaries
