package c02

import "strings"

func Artist(line string) string {
	i := strings.Index(line, " - ")
	if i < 0 {
		return line
	}
	return line[:i]
}
