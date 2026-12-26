// Package format decorates greetings.
package format

import "strings"

// Banner frames a message for a terminal.
func Banner(msg string) string {
	line := strings.Repeat("=", len(msg))
	return line + "\n" + msg + "\n" + line
}
