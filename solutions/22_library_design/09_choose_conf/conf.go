// Parse reads the settings file of a command line tool: one "key = value"
// per line. Other programs call it, and what they can do with a bad file
// depends on the error. An exported sentinel lets them branch with
// errors.Is, and a message that names the line lets a person find the
// mistake.
//
// Today the tool treats every line as a setting, so a blank line or a
// comment is reported as a syntax error.
//
// Ask yourself: Which lines of a settings file should Parse skip, and which
// should it reject?
//
// Done when: Parse skips blank lines and lines that start with "#", trims
// spaces around keys and values, and returns an error that matches
// ErrSyntax or ErrDuplicate with errors.Is and names the line.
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
