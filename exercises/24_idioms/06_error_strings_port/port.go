// I AM NOT DONE

// A Go error is read in the middle of a longer one: each caller adds what it
// was doing in front, so the user sees one line such as
//
//	load config: timeout: time: unknown unit "x" in duration "5x"
//
// For that to read as one sentence, error strings start in lower case (unless
// they start with a name like HTTP), end without punctuation, and skip
// "failed to", which every layer would repeat. grep errors.New in
// $(go env GOROOT)/src/strconv or net to see the house style.
//
// Adding context must not lose the cause: a caller still asks errors.Is
// whether the error is, say, a syntax error. go doc fmt.Errorf says which
// verb keeps the wrapped error findable.
//
// Done when:
//
//   - ParseListen gives every address in the test table its host and port.
//   - errors.Is finds ErrOutOfRange or strconv.ErrSyntax in its errors.
//   - Every error string in port.go, and every error that ParsePort and
//     ParseListen return, starts in lower case and ends without punctuation.
//   - No error says "failed to".
package port

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrOutOfRange = errors.New("Port out of range.")

// ParsePort reads a TCP port, 1 to 65535.
func ParsePort(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("Failed to parse port %q: %v", s, err)
	}
	if n < 1 || n > 65535 {
		return 0, fmt.Errorf("Port %d: %v", n, ErrOutOfRange)
	}
	return n, nil
}

// ParseListen splits a listen address such as "db:5432" into host and port.
func ParseListen(addr string) (string, int, error) {
	host, p, ok := strings.Cut(addr, ":")
	if !ok {
		return "", 0, fmt.Errorf("Address %q has no port!", addr)
	}
	n, err := ParsePort(p)
	if err != nil {
		return "", 0, fmt.Errorf("Failed to parse listen address %q: %v", addr, err)
	}
	return host, n, nil
}
