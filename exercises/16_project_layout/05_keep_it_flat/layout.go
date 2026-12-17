// I AM NOT DONE

// Small projects do not need cmd/, internal/ or pkg/. The official guide
// starts with the simplest layout: a small library is one package at the
// module root, and users import the module path itself.
//
//	go.mod       module github.com/acme/semver
//	semver.go    package semver   -> import "github.com/acme/semver"
//	semver_test.go
//
// Split a package once it has two jobs. Directories named for kinds of
// thing (models/, interfaces/, constants/) are a Java and MVC habit. Go
// groups code by what it does, and an interface with a single
// implementation is usually not needed.
//
// testdata/project is a 40-line version parser spread over six directories.
//
// TODO, inside testdata/project:
//  1. Put everything in one file, semver.go, package semver, at the root,
//     and the test next to it as semver_test.go.
//  2. Drop the Comparer interface and DefaultComparer: Compare becomes a
//     method on Version. Inline the constants and the helper.
//  3. Delete every subdirectory.
//
// Ask yourself: How many packages does this library need before a split helps?
package keepitflat
