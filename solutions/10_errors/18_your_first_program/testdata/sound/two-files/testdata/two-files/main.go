// Sound: a file of its own for the times, a type for them, and errors that are returned to main.

package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("usage: hours FILE")
	}
	f, err := os.Open(args[0])
	if err != nil {
		return err
	}
	defer f.Close()
	var total Time
	lines := bufio.NewScanner(f)
	for lines.Scan() {
		t, err := parse(lines.Text())
		if err != nil {
			return fmt.Errorf("%s: %w", args[0], err)
		}
		total += t
	}
	if err := lines.Err(); err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, total)
	return err
}
