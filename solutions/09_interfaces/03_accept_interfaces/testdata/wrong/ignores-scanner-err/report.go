// Wrong: a connection that breaks looks like the end of the log.

package report

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

type Row struct {
	Service string
	Errors  int
}

func WriteReport(w io.Writer, rows []Row) error {
	for _, r := range rows {
		if _, err := fmt.Fprintf(w, "%-8s %d\n", r.Service, r.Errors); err != nil {
			return err
		}
	}
	return nil
}

func CountErrors(r io.Reader) (int, error) {
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		if strings.Contains(sc.Text(), "level=error") {
			n++
		}
	}
	return n, nil
}
