// I AM NOT DONE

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
