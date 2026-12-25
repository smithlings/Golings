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

// ParseError is the error Parse returns for a bad line.
type ParseError struct {
	Line int    // the line number, from 1
	Text string // the line, without surrounding spaces
	Err  error  // ErrSyntax or ErrDuplicate
}

func (e *ParseError) Error() string { return fmt.Sprintf("line %d: %v", e.Line, e.Err) }

func (e *ParseError) Unwrap() error { return e.Err }

// Parse reads "key = value" lines. Blank lines and lines that start with "#"
// are skipped. A bad line gives a *ParseError that wraps ErrSyntax or
// ErrDuplicate.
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
			return nil, &ParseError{Line: n, Text: line, Err: ErrSyntax}
		}
		if _, dup := settings[key]; dup {
			return nil, &ParseError{Line: n, Text: line, Err: ErrDuplicate}
		}
		settings[key] = strings.TrimSpace(value)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	return settings, nil
}
