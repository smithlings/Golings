// Wrong: continue comes before the step to the next line, so an empty line is read for ever.

// Command hours adds up the times in a text file.
package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		stop(errors.New("start it with the name of one file: hours week.txt"))
	}
	text, err := os.ReadFile(os.Args[1])
	if err != nil {
		stop(err)
	}
	total := 0 // in minutes
	rest := string(text)
	for rest != "" {
		line, after, _ := strings.Cut(rest, "\n")
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := minutes(line)
		if err != nil {
			stop(err)
		}
		total += n
		rest = after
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
