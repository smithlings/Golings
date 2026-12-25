// I AM NOT DONE

// A module is a tree of packages with a go.mod at its root. The first line
// of go.mod names the module, and that name is the prefix of every import
// path inside it:
//
//	module example.org/team/lint          (go.mod)
//	import "example.org/team/lint/rules"  (the package in ./rules)
//
// There are no relative imports ("./rules") and no GOPATH-style short
// paths ("lint/rules"). For a module you publish, the path is where it
// lives, so `go get example.org/team/lint` can find it. From v2 on, the
// major version joins the path: example.org/team/lint/v2. Then a program can
// use v1 and v2 side by side, because they are two modules. v0 and v1 have
// nothing at the end.
//
// A module that you use can ask for a higher version of another one than you do. Go
// takes one version of each for the whole program, the highest that anybody asks for.
//
// The module to fix is testdata/greeter. It builds here, but nobody can fetch it
// under the path in its go.mod. Its code is published at github.com/acme/greeter,
// and CHANGELOG.md says which release is next.
//
// Ask yourself: What would a user type to fetch this module if the path in
// go.mod were wrong?
//
// Done when:
//
//   - The module path of testdata/greeter is where the code is published, in the
//     form that the next release needs.
//   - go run ./cmd/greet still builds and prints its greeting.
package modpath
