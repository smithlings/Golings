// Parse reads the settings file of a command line tool: one "key = value"
// per line. Other programs call it, and what they can do with a bad file
// depends on the error. An exported sentinel lets them branch with
// errors.Is, and a message that names the line lets a person find the
// mistake.
//
// TODO:
//  1. Parse skips blank lines and lines that start with "#".
//  2. Keys and values are trimmed, and an error names its line.
package conf

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"
)

var (
	// ErrSyntax means a line is not "key = value".
	ErrSyntax = errors.New("syntax error")
	// ErrDuplicate means a key is set twice.
	ErrDuplicate = errors.New("duplicate key")
)

// Parse reads the settings in r.
func Parse(r io.Reader) (map[string]string, error) {
	settings := make(map[string]string)
	sc := bufio.NewScanner(r)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		if !ok || key == "" {
			return nil, fmt.Errorf("line %d: %w", n, ErrSyntax)
		}
		if _, dup := settings[key]; dup {
			return nil, fmt.Errorf("line %d: %w", n, ErrDuplicate)
		}
		settings[key] = strings.TrimSpace(value)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	return settings, nil
}
