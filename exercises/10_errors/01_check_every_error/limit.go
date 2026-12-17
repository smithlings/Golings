// I AM NOT DONE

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
// Done when: ReadLimit returns the number and nil for a valid file, and 0
// with the error for a missing file or contents that are not a number.
package checkerrors

import (
	"os"
	"strconv"
	"strings"
)

// ReadLimit reads a file that holds one number, such as "100\n".
func ReadLimit(path string) (int, error) {
	data, _ := os.ReadFile(path)
	limit, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return limit, nil
}
