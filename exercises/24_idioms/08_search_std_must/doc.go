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
// Done when: the first line of ANSWER holds only the number of packages
// under GOROOT/src that have a non-test .go file with a line starting "func
// Must", skipping internal, vendor, cmd and testdata.
package searchmust
