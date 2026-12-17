// I AM NOT DONE

// A module is a tree of packages with a go.mod at its root. The first line
// of go.mod names the module, and that name is the prefix of every import
// path inside it:
//
//	module github.com/acme/billing        (go.mod)
//	import "github.com/acme/billing/tax"  (the package in ./tax)
//
// There are no relative imports ("./tax") and no GOPATH-style short paths
// ("billing/tax"). For a module you publish, the path is where it lives, so
// `go get github.com/acme/billing` can find it. From v2 on, the major
// version joins the path: github.com/acme/billing/v2.
//
// The module to fix is testdata/greeter. `go mod init` was run with the
// wrong name, and an import was written GOPATH-style.
//
// TODO:
//  1. Read testdata/greeter/go.mod and the import in cmd/greet/main.go.
//  2. The code is published at github.com/acme/greeter: fix go.mod so the
//     module path says so, and fix the import to match.
//
// Ask yourself: What would a user type to fetch this module if the path in
// go.mod were wrong?
package modpath
