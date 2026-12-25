// Wrong: the texts moved into constants and are as they were.

package port

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	rangeText = "Port out of range."
	parseText = "Failed to parse port %q: %w"
	noPort    = "Address %q has no port!"
)

var ErrOutOfRange = errors.New(rangeText)

// ParsePort reads a TCP port, 1 to 65535.
func ParsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf(parseText, s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("port %d: %w", n, ErrOutOfRange)
	}
	return n, nil
}

// ParseListen splits a listen address such as "db:5432" into host and port.
func ParseListen(addr string) (string, int, error) {
	host, p, ok := strings.Cut(addr, ":")
	if !ok {
		return "", 0, fmt.Errorf(noPort, addr)
	}
	n, err := ParsePort(p)
	if err != nil {
		return "", 0, fmt.Errorf("listen %q: %w", addr, err)
	}
	return host, n, nil
}
