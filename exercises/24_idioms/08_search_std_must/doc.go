// I AM NOT DONE

// Before you copy a pattern, see whether Go's own code uses it. The standard
// library ships as source with the toolchain, so you can search it offline:
//
//	cd "$(go env GOROOT)/src" && grep -rn --include='*.go' '^func Parse' net/
//	go doc -all regexp
//
// grep sees every file. go doc shows the API for your own GOOS only, so a
// Windows-only function will not show up. internal, vendor and cmd are not
// public API. Read three or four hits before you trust a pattern.
//
// TODO:
//  1. Count the packages under GOROOT/src with a .go file, not _test.go, that
//     has a line starting "func Must". Skip internal, vendor, cmd, testdata.
//  2. Write the number alone on the first line of ANSWER.
package searchmust
