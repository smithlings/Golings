// This code compiles and answers most requests correctly. That is the trap:
// untidy code hides bugs that tidy code cannot. Two Go habits fix it.
//
// Keep the ok or err a function returns, and use the value only inside the
// branch where it is valid:
//
//	if name, ok := strings.CutPrefix(key, "user:"); ok { ... }
//
// Compare one value with several constants in a switch with a case list,
// not in a chain of != joined by &&.
//
// TODO:
//  1. Answer the questions in PREDICT.md. The tests will not run until you do.
//  2. Rewrite Status so that no result is thrown away with _ and method is
//     compared in a switch. Every status in the test table must still hold.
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
