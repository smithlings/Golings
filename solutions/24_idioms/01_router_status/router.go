// This code compiles and answers most requests correctly. That is the trap:
// untidy code hides bugs that tidy code cannot.
//
// Many Go functions return a second result, an ok or an err, that says
// whether the first one means anything. When it is false or non-nil, the
// first result is a fallback (a zero, or the input unchanged), and nothing
// about it looks wrong. A map lookup works the same way:
//
//	if port, ok := ports[service]; ok { ... }
//
// go doc on a function says what it returns when it fails; read that before
// you decide a result can be ignored. And when one value is checked against
// a fixed set of constants, a Go reader expects a switch, not a chain of
// comparisons joined with && or ||.
//
// Done when: Status gives every request in the test table its listed status,
// router.go throws no result away with _, and method is not compared with a
// chain of !=.
package routerstatus

import (
	"strconv"
	"strings"
)

// Status returns the HTTP status a small API answers for a request:
// 405 for a method it does not allow, 200 for /health and for the users
// /users/1 to /users/100, and 404 for everything else.
func Status(method, path string) int {
	switch method {
	case "GET", "POST", "HEAD":
	default:
		return 405
	}

	if path == "/health" {
		return 200
	}

	if idStr, ok := strings.CutPrefix(path, "/users/"); ok {
		if id, err := strconv.Atoi(idStr); err == nil && id >= 1 && id <= 100 {
			return 200
		}
	}

	return 404
}
