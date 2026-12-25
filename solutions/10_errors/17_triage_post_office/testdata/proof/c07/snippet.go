package c07

import (
	"fmt"
	"io"
)

func Report(w io.WriteCloser, lines []string) (err error) {
	defer func() { err = w.Close() }()

	for _, line := range lines {
		if _, err := fmt.Fprintln(w, line); err != nil {
			return err
		}
	}
	return nil
}
