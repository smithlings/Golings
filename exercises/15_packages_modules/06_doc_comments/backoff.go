// I AM NOT DONE

// `go doc` and pkg.go.dev render the comment directly above a declaration,
// so Go has conventions for them:
//
//   - The package comment starts "Package <name> ...". A long one goes in its
//     own file, doc.go, which holds only that comment and the package clause.
//   - A comment on an exported name starts with that name and is a full
//     sentence: "// Parse reads ...", not "// this function parses".
//
// This header is separated from the package clause by a blank line, so it is
// not the package comment. Check your work with `go doc -all .` in this
// directory.
//
// Ask yourself: What would go doc show if the comment did not start with the
// name?
//
// Done when: a doc.go holds a package comment starting "Package backoff",
// every exported name (Delay, Policy and its methods) has a comment that
// starts with the name, and Delay and Policy still compute the same delays.

package backoff

import "time"

// this function works out the wait before retry number attempt (counting
// from 0): 100ms, 200ms, 400ms and so on, doubling each time.
func Delay(attempt int) time.Duration {
	return 100 * time.Millisecond << attempt
}

type Policy struct {
	Base time.Duration
	Max  time.Duration
}

// Returns the wait before retry number attempt, never more than p.Max.
func (p Policy) Delay(attempt int) time.Duration {
	return min(p.Base<<attempt, p.Max)
}
