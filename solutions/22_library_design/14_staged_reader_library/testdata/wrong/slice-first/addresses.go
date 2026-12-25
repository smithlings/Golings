// Wrong: All reads everything before the loop gets the first address.

package addresses

import (
	"bufio"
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
	all, bad, err := read(r)
	if err != nil {
		return nil, err
	}
	if len(bad) > 0 {
		return nil, bad
	}
	return all, nil
}

// All returns the addresses in r one by one.
func All(r io.Reader) iter.Seq2[Address, error] {
	return func(yield func(Address, error) bool) {
		all, bad, err := read(r)
		for _, a := range all {
			if !yield(a, nil) {
				return
			}
		}
		for _, b := range bad {
			if !yield(Address{}, BadLines{b}) {
				return
			}
		}
		if err != nil {
			yield(Address{}, err)
		}
	}
}

// read returns all addresses and all bad lines.
func read(r io.Reader) (all []Address, bad BadLines, err error) {
	lines := bufio.NewScanner(r)
	for n := 1; lines.Scan(); n++ {
		line := strings.TrimSpace(lines.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if a, reason := parse(line); reason != "" {
			bad = append(bad, BadLine{n, reason})
		} else {
			all = append(all, a)
		}
	}
	return all, bad, lines.Err()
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
