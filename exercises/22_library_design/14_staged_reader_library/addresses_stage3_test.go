//go:build stage3

// Stage 3 of 3. A new customer, the post office, has a file with all addresses of the
// country. It does not fit into memory. Add All(r io.Reader) iter.Seq2[Address, error],
// for use in a range loop:
//
//   - it hands out each address as soon as its line has been read, and reads on only
//     when the loop wants more.
//   - when the loop ends early, it stops reading.
//   - a bad line comes in its place, as an empty Address and an error that wraps a
//     BadLines with this one line. Then the loop goes on with the next line.
//   - if reading from r fails, the last thing that comes is an empty Address and an error
//     that wraps that one. A line that was cut off by it does not come at all.
//
// Programs that use ReadFile and Read must not notice anything.

package addresses

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

// country is a file that never ends. It arrives line by line.
type country struct {
	lines int    // so many have been read
	rest  string // of the last line
}

func (c *country) Read(p []byte) (int, error) {
	if c.rest == "" {
		if c.lines == 100_000 {
			return 0, errors.New("the test stops here, at line 100000")
		}
		c.lines++
		c.rest = fmt.Sprintf("Person %d | Long Road %d | Oslo\n", c.lines, c.lines)
	}
	n := copy(p, c.rest)
	c.rest = c.rest[n:]
	return n, nil
}

func TestAllReadsOnlyWhatIsNeeded(t *testing.T) {
	c := &country{}
	n := 0
	for a, err := range All(c) {
		if err != nil {
			t.Fatalf("All read %d lines, and the loop had %d addresses by then: %v", c.lines, n, err)
		}
		n++
		if want := (Address{fmt.Sprint("Person ", n), fmt.Sprint("Long Road ", n), "Oslo"}); a != want {
			t.Fatalf("address %d is %q, want %q", n, a, want)
		}
		if c.lines != n {
			t.Fatalf("the loop got address %d after All had read %d lines, want it after %d", n, c.lines, n)
		}
		if n == 3 {
			break
		}
	}
	if c.lines != 3 {
		t.Errorf("the loop ended after three addresses, and All read %d lines", c.lines)
	}
}

func TestAllGoesOnAfterABadLine(t *testing.T) {
	ada := Address{"Ada Berg", "Hill Street 5", "Oslo"}
	jonas := Address{"Jonas Lie", "Harbour Road 12", "Bergen"}
	want := []string{"[2]", fmt.Sprintf("%q", ada), "[5]", "[11]", fmt.Sprintf("%q", jonas), "the end: " + errHungUp.Error()}
	var got []string
	for a, err := range All(io.MultiReader(strings.NewReader(threeMistakes), iotest.ErrReader(errHungUp))) {
		switch {
		case err != nil && a != Address{}:
			got = append(got, fmt.Sprintf("%q together with the error %v", a, err))
		case errors.Is(err, errHungUp):
			got = append(got, "the end: "+errHungUp.Error())
		case err != nil:
			got = append(got, lineNumbers(err))
		default:
			got = append(got, fmt.Sprintf("%q", a))
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("lines 2, 5 and 11 are bad, and the reader fails after line 12: the loop got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

func TestLoopEndsAtABadLine(t *testing.T) {
	n := 0
	for range All(strings.NewReader(threeMistakes)) {
		if n++; n == 1 {
			break
		}
	}
	if n != 1 {
		t.Errorf("the loop ended at the first bad line, and it ran %d times", n)
	}
}

// The connection breaks off in the middle of a town, or right after a line.
func TestAllBreaksOffInsideALine(t *testing.T) {
	for _, cut := range []string{"Jonas Lie | Harbour Road 12 | Ber", "Jonas Lie | Harb", ""} {
		text := "Ada Berg | Hill Street 5 | Oslo\n" + cut
		for name, r := range map[string]io.Reader{
			"the error came after the text": io.MultiReader(strings.NewReader(text), iotest.ErrReader(errHungUp)),
			"the error came with the text":  &together{text},
		} {
			var got []string
			for a, err := range All(r) {
				if errors.Is(err, errHungUp) {
					got = append(got, "the end")
				} else {
					got = append(got, fmt.Sprintf("%q %v", a, err))
				}
			}
			want := []string{fmt.Sprintf("%q <nil>", Address{"Ada Berg", "Hill Street 5", "Oslo"}), "the end"}
			if !slices.Equal(got, want) {
				t.Errorf("reading failed after %q, and %s: the loop got\n%s\nwant\n%s", text, name, strings.Join(got, "\n"), strings.Join(want, "\n"))
			}
		}
	}
}

// together returns its text and errHungUp in one call.
type together struct{ text string }

func (r *together) Read(p []byte) (int, error) {
	n := copy(p, r.text)
	r.text = r.text[n:]
	return n, errHungUp
}
