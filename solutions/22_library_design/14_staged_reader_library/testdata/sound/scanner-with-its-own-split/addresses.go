// Sound: keeps the Scanner, and tells it how to cut the text into lines. The last piece counts only if the reader ended with io.EOF.

package addresses

import (
	"bufio"
	"bytes"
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
		src := &source{r: r}
		lines := bufio.NewScanner(src)
		lines.Split(src.wholeLines)
		for n := 1; lines.Scan(); n++ {
			line := strings.TrimSpace(lines.Text())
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
		if err := lines.Err(); err != nil {
			yield(Address{}, err)
		}
	}
}

// source remembers how reading ended.
type source struct {
	r   io.Reader
	err error
}

func (s *source) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	s.err = err
	return n, err
}

// wholeLines is a bufio.ScanLines that leaves out a line which was cut off.
func (s *source) wholeLines(data []byte, atEOF bool) (int, []byte, error) {
	if atEOF && s.err != io.EOF && !bytes.Contains(data, []byte("\n")) {
		return 0, nil, nil
	}
	return bufio.ScanLines(data, atEOF)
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
