// Accept interfaces, return structs. A function that only writes should take
// an io.Writer. An *os.File parameter limits it to files, while io.Writer
// also accepts a network connection, an HTTP response, a bytes.Buffer in a
// test, and anything else with a Write method. The same goes for io.Reader
// on the reading side.
//
//	func Render(w io.Writer, p Page) error {
//		_, err := fmt.Fprintf(w, "<h1>%s</h1>", p.Title)
//		return err
//	}
//
// bufio.Scanner reads an io.Reader line by line:
//
//	sc := bufio.NewScanner(r)
//	for sc.Scan() { line := sc.Text() }
//	return sc.Err()
//
// TODO:
//  1. Make WriteReport take an io.Writer instead of an *os.File.
//  2. Make CountErrors take an io.Reader instead of a file path, and count
//     the lines that contain "level=error" with a bufio.Scanner.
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
	return n, sc.Err()
}
