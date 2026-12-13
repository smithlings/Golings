// An error in Go is a value returned next to the result. The idiom is to
// check it straight away and return early. The normal path then runs down
// the left edge of the function, and every failure exits near the top:
//
//	f, err := os.Open(path)
//	if err != nil {
//		return nil, err
//	}
//	// use f
//
// Throwing an error away with _ makes the function lie: it reports success
// with a zero value that looks like a real answer.
//
// TODO:
//  1. Check both errors in ReadLimit and return them (with 0) instead of
//     dropping them.
package checkerrors

import (
	"os"
	"strconv"
	"strings"
)

// ReadLimit reads a file that holds one number, such as "100\n".
func ReadLimit(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	limit, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, err
	}
	return limit, nil
}
