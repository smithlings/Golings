// Wrong: Atoi reads "+5" as 5, so /users/+5 is another name for /users/5.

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
