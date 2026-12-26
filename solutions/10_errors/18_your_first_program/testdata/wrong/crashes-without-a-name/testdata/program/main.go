// Wrong: takes os.Args[1] without a look at how many there are.

// Command hours adds up the times in a text file.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	text, err := os.ReadFile(os.Args[1])
	if err != nil {
		stop(err)
	}
	total := 0 // in minutes
	for line := range strings.Lines(string(text)) {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := minutes(line)
		if err != nil {
			stop(err)
		}
		total += n
	}
	fmt.Printf("%d:%02d\n", total/60, total%60)
}

func stop(err error) {
	fmt.Fprintln(os.Stderr, "hours:", err)
	os.Exit(1)
}

// minutes returns the time at the front of a line: 95 for "1:35 garden".
func minutes(line string) (int, error) {
	h, m, _ := strings.Cut(strings.Fields(line)[0], ":")
	hours, err1 := strconv.Atoi(h)
	mins, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || strings.ContainsAny(h+m, "+-") || mins > 59 || len(m) != 2 {
		return 0, fmt.Errorf("this line does not begin with a time such as 7:45: %s", line)
	}
	return hours*60 + mins, nil
}
