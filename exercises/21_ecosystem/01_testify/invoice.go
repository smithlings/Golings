// I AM NOT DONE

// github.com/stretchr/testify is a widely used assertion library for Go
// tests. In this exercise the code below is correct and the test is broken.
// Fix the assertions in invoice_test.go, then delete the marker in this
// file once the tests pass.
//
// testify has two assertion packages:
//
//	assert.Equal(t, want, got) // records a failure and keeps going
//	require.Equal(t, want, got) // records a failure and stops the test (t.FailNow)
//
// Use require when the next line depends on this one, such as a nil error
// check before using the value. Use assert for independent checks. Pass the
// expected value first and the actual value second, or the failure message
// labels them the wrong way round. assert.Equal compares types too, so
// int(4200) and int64(4200) are not equal. Check wrapped errors with
// assert.ErrorIs.
//
// The standard testing package is enough for most tests, and t.Errorf with
// a clear message reads as well. testify makes sense when your team already
// uses it.
//
// Ask yourself: Which failure should stop the test, and which should let it
// keep checking?
//
// Done when: invoice_test.go passes against this code: it stops at a failed
// ParseLine error check before using the Line, compares TotalCents with an
// expected total of the same type in the right order, and accepts any error
// that wraps ErrBadLine.
package testify

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var ErrBadLine = errors.New("bad invoice line")

type Line struct {
	Item      string
	Qty       int
	UnitCents int64
}

func (l Line) TotalCents() int64 { return int64(l.Qty) * l.UnitCents }

// ParseLine reads "ITEM xQTY @ CENTS", for example "widget x2 @ 2100".
func ParseLine(s string) (Line, error) {
	var l Line
	var qty, unit string
	if n, _ := fmt.Sscanf(s, "%s x%s @ %s", &l.Item, &qty, &unit); n != 3 {
		return Line{}, fmt.Errorf("%q: %w", s, ErrBadLine)
	}
	var err error
	if l.Qty, err = strconv.Atoi(qty); err != nil || l.Qty <= 0 {
		return Line{}, fmt.Errorf("%q: quantity must be a positive number: %w", s, ErrBadLine)
	}
	if l.UnitCents, err = strconv.ParseInt(strings.TrimSpace(unit), 10, 64); err != nil {
		return Line{}, fmt.Errorf("%q: price: %w", s, ErrBadLine)
	}
	return l, nil
}
