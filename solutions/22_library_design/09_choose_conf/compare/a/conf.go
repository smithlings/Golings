// Package conf reads the settings file of a command line tool.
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

// Parse reads "key = value" lines. Blank lines and lines that start with "#"
// are skipped. A bad line gives an error that wraps ErrSyntax or
// ErrDuplicate and names the line.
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
