// Three programs of a removal firm read address files, and each has its own code for
// it. You write the package that they will share. Other people import it, so what you
// export today has to stay.
//
// This exercise comes in three stages. Each stage adds tests, and the runner shows
// the next one only once the current one passes. After each stage it prints how many
// lines you changed, next to what the reference changed. Write stage 1 the way you
// would at work, without guessing what comes next.
//
// An address file has one address on each line:
//
//	# Customers in May
//	Ada Berg | Hill Street 5 | Oslo
//
//	Jonas Lie | Harbour Road 12 | Bergen
//
// Done when:
//
//   - ReadFile returns an Address for each line of the file at path that has one, in
//     order. Spaces around the three parts are dropped.
//   - empty lines and lines that start with # are skipped.
//   - a line that does not have exactly three parts, or has an empty one, is an error.
//     It contains the path and the number of the line, and ReadFile then returns no
//     addresses.
//   - if the file does not exist, the error wraps fs.ErrNotExist.
//   - the file is closed afterwards, whatever happened. No line is longer than 10,000
//     bytes.
//   - Stages 2 and 3 follow. The runner shows them when you get there.
package addresses

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"strings"
)

// Address says where somebody lives.
type Address struct {
	Name   string
	Street string
	Town   string
}

// BadLine is a line that is not an address.
type BadLine struct {
	Line   int
	Reason string
}

// BadLines is the error about all bad lines of a file, in their order.
type BadLines []BadLine

func (b BadLines) Error() string {
	var text []string
	for _, l := range b {
		text = append(text, fmt.Sprintf("line %d: %s", l.Line, l.Reason))
	}
	return strings.Join(text, "; ")
}

// ReadFile returns the addresses in the file at path.
func ReadFile(path string) ([]Address, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err // it names the path already
	}
	defer f.Close()

	all, err := Read(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return all, nil
}

// Read returns the addresses in r, or an error that is about all of its bad lines.
func Read(r io.Reader) ([]Address, error) {
	var all []Address
	var bad BadLines
	for a, err := range All(r) {
		var line BadLines
		if errors.As(err, &line) {
			bad = append(bad, line...)
		} else if err != nil {
			return nil, err
		} else {
			all = append(all, a)
		}
	}
	if len(bad) > 0 { // a nil BadLines in an error would not be nil
		return nil, bad
	}
	return all, nil
}

// All returns the addresses in r one by one, and reads only as far as it has to. For
// a bad line the error is a BadLines with one element. Any other error is the end.
func All(r io.Reader) iter.Seq2[Address, error] {
	return func(yield func(Address, error) bool) {
		in := bufio.NewReader(r)
		for n, last := 1, false; !last; n++ {
			line, readErr := in.ReadString('\n')
			last = readErr == io.EOF
			if readErr != nil && !last { // the line may be cut off
				yield(Address{}, readErr)
				return
			}
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			var err error
			a, reason := parse(line)
			if reason != "" {
				err = BadLines{{n, reason}}
			}
			if !yield(a, err) {
				return
			}
		}
	}
}

// parse reads one line with an address. If it is bad, reason says why.
func parse(line string) (a Address, reason string) {
	parts := strings.Split(line, "|")
	if len(parts) != 3 {
		return Address{}, fmt.Sprintf("%d parts, want name | street | town", len(parts))
	}
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
		if parts[i] == "" {
			return Address{}, fmt.Sprintf("part %d is empty, want name | street | town", i+1)
		}
	}
	return Address{Name: parts[0], Street: parts[1], Town: parts[2]}, ""
}
