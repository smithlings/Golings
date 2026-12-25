//go:build stage2

// Stage 2 of 3. The website wants to use the package too. There a customer uploads her
// address file, so it never lies on the disk. If it has ten mistakes, she wants to see
// all ten at once, and the page marks the lines. Add
//
//	func Read(r io.Reader) ([]Address, error)
//
//	type BadLine struct {
//		Line   int    // the first line is 1
//		Reason string // for people
//	}
//
//	type BadLines []BadLine // is an error
//
// Read follows the same rules for a line as ReadFile. If there are bad lines, it returns
// no addresses, and an error that wraps a BadLines with all of them, in order. Its text
// contains the number of each. If reading from r fails, the error wraps that one, and the
// bad lines do not matter. ReadFile now reports all bad lines in the same way, and still
// names the path.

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

func TestRead(t *testing.T) {
	got, err := Read(strings.NewReader(may))
	if err != nil || !slices.Equal(got, wantMay) {
		t.Errorf("Read = %q, %v, want %q", got, err, wantMay)
	}
}

// Lines 2, 5 and 11 are bad.
const threeMistakes = `# May
Bo Lund | Oslo
Ada Berg | Hill Street 5 | Oslo

Bo Lund | | Oslo
#
#
#
#
#
Bo Lund | Hill Street 7 | 2nd floor | Oslo
Jonas Lie | Harbour Road 12 | Bergen
`

// lineNumbers returns the lines that err blames, or what is wrong with err.
func lineNumbers(err error) string {
	var bad BadLines
	if !errors.As(err, &bad) {
		return fmt.Sprintf("no BadLines, but %v", err)
	}
	var lines []int
	for _, b := range bad {
		if b.Reason == "" {
			return fmt.Sprintf("line %d without a Reason", b.Line)
		}
		if !strings.Contains(err.Error(), fmt.Sprint(b.Line)) {
			return fmt.Sprintf("line %d, which is not in the text %q", b.Line, err)
		}
		lines = append(lines, b.Line)
	}
	return fmt.Sprint(lines)
}

func TestAllBadLinesAtOnce(t *testing.T) {
	got, err := Read(strings.NewReader(threeMistakes))
	if lines := lineNumbers(err); lines != "[2 5 11]" || len(got) != 0 {
		t.Errorf("lines 2, 5 and 11 are bad: Read returned %d addresses, and its error has %s, want none and [2 5 11]", len(got), lines)
	}
	path := write(t, threeMistakes)
	got, err = ReadFile(path)
	if lines := lineNumbers(err); lines != "[2 5 11]" || len(got) != 0 {
		t.Errorf("lines 2, 5 and 11 are bad: ReadFile returned %d addresses, and its error has %s, want none and [2 5 11]", len(got), lines)
	}
	if err != nil && !strings.Contains(err.Error(), path) {
		t.Errorf("lines 2, 5 and 11 are bad: ReadFile returned the error %q, want one with the path", err)
	}
}

var errHungUp = errors.New("the browser hung up")

func TestUploadBreaksOff(t *testing.T) {
	for name, line := range map[string]string{"one address": "Ada Berg | Hill Street 5 | Oslo\n", "one bad line": "Bo Lund | Oslo\n"} {
		upload := io.MultiReader(strings.NewReader(line), iotest.ErrReader(errHungUp))
		got, err := Read(upload)
		if !errors.Is(err, errHungUp) || len(got) != 0 {
			t.Errorf("the upload broke off after %s: Read = %q, %v, want no addresses and an error that wraps %q", name, got, err, errHungUp)
		}
	}
}
