// I AM NOT DONE

// Accept interfaces, return structs. A function that only writes should take
// an io.Writer. An *os.File parameter limits it to files, while io.Writer
// also accepts a network connection, an HTTP response, a bytes.Buffer in a
// test, and anything else with a Write method. The same goes for io.Reader
// on the reading side.
//
// bufio.Scanner reads an io.Reader line by line. Check its Err method once
// the loop ends.
//
// Done when: WriteReport writes a []Row to any io.Writer, such as a
// bytes.Buffer, and CountErrors counts the lines read from an io.Reader
// that contain "level=error".
package report

import (
	"fmt"
	"os"
	"strings"
)

type Row struct {
	Service string
	Errors  int
}

func WriteReport(f *os.File, rows []Row) error {
	for _, r := range rows {
		if _, err := fmt.Fprintf(f, "%-8s %d\n", r.Service, r.Errors); err != nil {
			return err
		}
	}
	return nil
}

func CountErrors(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "level=error") {
			n++
		}
	}
	return n, nil
}
