package main

import (
	"fmt"
	"strings"
)

const raceFence = "=================="

// trimRaces puts what the tests say first and the first data race after it.
// One unprotected field can produce hundreds of reports, and they push the
// failure messages off the screen.
func trimRaces(out string) string {
	var rest, first []string
	races, inside := 0, false
	lines := strings.Split(out, "\n")
	for i, line := range lines {
		switch {
		case inside:
			if races == 1 {
				first = append(first, line)
			}
			inside = line != raceFence
		case line == raceFence && i+1 < len(lines) && strings.HasPrefix(lines[i+1], "WARNING: DATA RACE"):
			inside = true
			races++
			if races == 1 {
				first = append(first, line)
			}
		default:
			rest = append(rest, line)
		}
	}
	if races == 0 {
		return out
	}
	s := strings.TrimRight(strings.Join(rest, "\n"), "\n") + "\n\n" + strings.Join(first, "\n") + "\n"
	if races > 1 {
		s += fmt.Sprintf("This is the first of %d race reports. To see them all, run go test -race yourself.\n", races)
	}
	return s
}
