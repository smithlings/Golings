// I AM NOT DONE

// Accept interfaces, return structs. A function that only writes does not
// need a file: it needs something it can call Write on. Asking for the
// concrete *os.File limits callers to files, while a small interface also
// admits a network connection, an HTTP response, a bytes.Buffer in a test,
// and anything else with the method. The io package has the small
// interfaces for the writing and the reading side.
//
// A bufio.Scanner reads line by line from such a reader. Check its Err
// method once the loop ends:
//
//	lines := bufio.NewScanner(r)
//	for lines.Scan() { // false after the last line, or when reading fails
//		fmt.Println(lines.Text())
//	}
//
// Done when: WriteReport writes a []Row to any destination, such as a
// bytes.Buffer, and CountErrors counts the lines read from any source,
// such as a strings.Reader, that contain "level=error", and returns the error
// when reading breaks off half way.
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
