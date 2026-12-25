// Wrong: the error from ReadFile is still thrown away, so a missing file reads as bad syntax.

package checkerrors

import (
	"os"
	"strconv"
	"strings"
)

// ReadLimit reads a file that holds one number, such as "100\n".
func ReadLimit(path string) (int, error) {
	data, _ := os.ReadFile(path)
	limit, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		return 0, err
	}
	return limit, nil
}
