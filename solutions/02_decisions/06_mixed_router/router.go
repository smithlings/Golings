// Mixed: if with init, short-circuit, switch with several values, plus
// strings and strconv from chapter 01.
//
// Status picks the HTTP status code a tiny API would answer with.
// strings.CutPrefix removes a prefix and reports whether it was there:
//
//	id, ok := strings.CutPrefix("/orders/7", "/orders/") // "7", true
//
// TODO: implement Status so that
//   - any method other than GET, HEAD or POST gives 405
//   - "/health" gives 200
//   - "/users/<id>" gives 200 when id is a number from 1 to 100,
//     and 404 otherwise
//   - every other path gives 404
//
// Use a switch for the method, and an if with an init statement for the
// parse.
package router

import (
	"strconv"
	"strings"
)

func Status(method, path string) int {
	switch method {
	case "GET", "HEAD", "POST":
		// allowed: carry on below
	default:
		return 405
	}
	if path == "/health" {
		return 200
	}
	if raw, ok := strings.CutPrefix(path, "/users/"); ok {
		if id, err := strconv.Atoi(raw); err == nil && id >= 1 && id <= 100 {
			return 200
		}
	}
	return 404
}
