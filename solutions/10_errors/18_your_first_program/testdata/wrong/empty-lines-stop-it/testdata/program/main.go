// Wrong: an empty line counts as a mistake.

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
	for line := range strings.Lines(string(text)) {
		line = strings.TrimSpace(line)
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
	word, _, _ := strings.Cut(line, " ")
	h, m, _ := strings.Cut(word, ":")
	hours, err1 := strconv.Atoi(h)
	mins, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || strings.ContainsAny(h+m, "+-") || mins > 59 || len(m) != 2 {
		return 0, fmt.Errorf("this line does not begin with a time such as 7:45: %s", line)
	}
	return hours*60 + mins, nil
}
