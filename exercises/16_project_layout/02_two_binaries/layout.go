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
// TODO, inside testdata/project (it does not build: main is declared twice):
//  1. Move the CLI to cmd/todo/main.go and the server to
//     cmd/todo-server/main.go.
//  2. Move the shared code in store.go to internal/store/ as package store,
//     export what the commands call, and import it from both.
//
// Ask yourself: Why would two commands in one directory fail to build?
package twobinaries
