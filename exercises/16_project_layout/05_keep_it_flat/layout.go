// I AM NOT DONE

// Small projects do not need cmd/, internal/ or pkg/. The official guide
// starts with the simplest layout: a small library is one package at the
// module root, and users import the module path itself.
//
//	go.mod         module example.org/ratelimit
//	limiter.go     package ratelimit
//	limiter_test.go
//
// and users write import "example.org/ratelimit".
//
// Split a package once it has two jobs. Directories named for kinds of
// thing (models/, interfaces/, constants/) are a Java and MVC habit. Go
// groups code by what it does, and an interface with a single
// implementation is usually not needed.
//
// testdata/project is a 40-line version parser spread over six directories.
//
// Ask yourself: How many packages does this library need before a split helps?
//
// Done when: testdata/project is one package, semver, at the module root that
// another module can import as github.com/acme/semver, with no Comparer
// interface or DefaultComparer and no subdirectories, not even empty ones, and
// go vet and go test pass. The test moves with the code. Change its call of
// Compare.
package keepitflat
