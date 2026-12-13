// Mixed: loops, labels and switch, with strings from chapter 01.
//
// Tally reads log lines of the form "LEVEL message" and reports:
//   - errors: lines whose level is ERROR or FATAL
//   - warnings: lines whose level is WARN
//   - firstError: the 1-based line number of the first error or fatal
//     line, or -1 when there is none
//
// Blank lines are skipped but still count toward line numbers. A line
// that is exactly "EOF" ends the log: nothing after it counts.
//
// TODO: implement Tally. You will want range with an index, a switch
// with several values in one case, strings.Cut (or strings.Fields), and a
// labeled break for "EOF".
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
