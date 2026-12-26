// Wrong: looks for overflow as a negative product, but a product can also wrap to a positive one.

package size

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var units = map[string]int64{"": 1, "B": 1, "KB": 1 << 10, "MB": 1 << 20, "GB": 1 << 30}

// ParseSize reads a size such as "512", "10KB" or "2GB" and returns bytes.
func ParseSize(s string) (int64, error) {
	n, err := parse(s)
	if err != nil {
		return 0, fmt.Errorf("size %q: %w", s, err)
	}
	return n, nil
}

func parse(s string) (int64, error) {
	digits := strings.TrimLeft(s, "0123456789")
	i := len(s) - len(digits)
	if i == 0 {
		return 0, errors.New("no number")
	}
	num, err := strconv.ParseInt(s[:i], 10, 64)
	if err != nil {
		return 0, err
	}
	unit, ok := units[s[i:]]
	if !ok {
		return 0, fmt.Errorf("unknown unit %q", s[i:])
	}
	if num*unit < 0 {
		return 0, errors.New("too big")
	}
	return num * unit, nil
}
