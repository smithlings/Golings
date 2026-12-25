// Wrong: /healthz starts with /health too.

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
	if strings.HasPrefix(path, "/health") {
		return 200
	}
	if raw, ok := strings.CutPrefix(path, "/users/"); ok {
		if id, err := strconv.ParseUint(raw, 10, 64); err == nil && id >= 1 && id <= 100 {
			return 200
		}
	}
	return 404
}
