// Sound: the level is declared on a line before the switch.

package tally

import "strings"

func Tally(lines []string) (errors, warnings, firstError int) {
	firstError = -1
scan:
	for i, line := range lines {
		level, _, _ := strings.Cut(line, " ")
		switch level {
		case "":
			continue
		case "EOF":
			break scan
		case "WARN":
			warnings++
		case "ERROR", "FATAL":
			errors++
			if firstError == -1 {
				firstError = i + 1
			}
		}
	}
	return errors, warnings, firstError
}
