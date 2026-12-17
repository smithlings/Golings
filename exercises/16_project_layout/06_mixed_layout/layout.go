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
// TODO, inside testdata/project:
//  1. Give each binary its own directory under cmd/ and delete src/.
//  2. Split utils/. The base-62 encoder becomes package code, and the URL
//     check moves into the store.
//  3. Move pkg/store to internal/store and export what the commands call.
//  4. `go run ./cmd/shorty https://go.dev` panics. Read the panic and fix it.
//
// Ask yourself: Which parts of this project does each binary actually need?
package mixedlayout
