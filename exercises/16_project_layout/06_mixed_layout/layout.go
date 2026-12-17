// I AM NOT DONE

// Mixed: everything in this chapter, plus exported names (chapter 15) and
// maps (a nil map can be read but panics on write, so make it first).
//
// testdata/project is a URL shortener with two binaries: shorty, a CLI, and
// shortyd, a server. It has every layout smell at once and does not build.
// The target, from the module root:
//
//	cmd/shorty/main.go     cmd/shortyd/main.go
//	internal/code/         Encode, from utils
//	internal/store/        the store, from pkg/, plus the URL check
//	                       (unexported: only the store uses it)
//
// Ask yourself: Which parts of this project does each binary actually need?
//
// Done when: testdata/project has package main in cmd/shorty and cmd/shortyd,
// package code in internal/code, package store in internal/store, no pkg/, go
// vet ./... is clean, go run ./cmd/shorty https://go.dev https://pkg.go.dev
// prints a short code for each URL, and shorty refuses an ftp URL.
package mixedlayout
