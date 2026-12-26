// Wrong: a line that starts with ERRORS or WARNINGS counts as well.

package tally

import "strings"

func Tally(lines []string) (errors, warnings, firstError int) {
	firstError = -1
scan:
	for i, line := range lines {
		switch level, _, _ := strings.Cut(line, " "); {
		case line == "":
			continue
		case line == "EOF":
			break scan
		case strings.HasPrefix(level, "WARN"):
			warnings++
		case strings.HasPrefix(level, "ERROR"), strings.HasPrefix(level, "FATAL"):
			errors++
			if firstError == -1 {
				firstError = i + 1
			}
		}
	}
	return errors, warnings, firstError
}
