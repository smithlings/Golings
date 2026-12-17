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
// major version joins the path: example.org/team/lint/v2.
//
// The module to fix is testdata/greeter. It does not build, and its code
// is published at github.com/acme/greeter.
//
// Ask yourself: What would a user type to fetch this module if the path in
// go.mod were wrong?
//
// Done when: testdata/greeter's module path matches where the code is
// published, and go run ./cmd/greet builds and prints its greeting.
package modpath
