package main

import (
	"fmt"
	"strings"
)

// Time is a number of minutes.
type Time int

func (t Time) String() string { return fmt.Sprintf("%d:%02d", int(t)/60, int(t)%60) }

// parse reads the time at the front of a line. An empty line is no time at all.
func parse(line string) (Time, error) {
	words := strings.Fields(line)
	if len(words) == 0 {
		return 0, nil
	}
	h, m, ok := strings.Cut(words[0], ":")
	if !ok || h == "" || len(m) != 2 || strings.Trim(h+m, "0123456789") != "" || m[0] > '5' {
		return 0, fmt.Errorf("no time in %q", line)
	}
	t := 0
	for _, d := range h {
		t = 10*t + int(d-'0')
	}
	return Time(t*60 + int(m[0]-'0')*10 + int(m[1]-'0')), nil
}
