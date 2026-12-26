package invoice

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Line is one line of an order: a SKU and how many of it.
type Line struct {
	SKU string
	Qty int
}

// String returns the line the way ParseLine reads it.
func (l Line) String() string {
	return l.SKU + " " + strconv.Itoa(l.Qty)
}

// ParseLine reads "SKU QTY", such as "MUG-01 3". Any run of spaces or tabs
// separates the two, and the quantity must be at least 1.
func ParseLine(s string) (Line, error) {
	fields := strings.Fields(s)
	switch len(fields) {
	case 0:
		return Line{}, errors.New("empty line")
	case 1:
		return Line{}, fmt.Errorf("line %q has no quantity", s)
	case 2:
	default:
		return Line{}, fmt.Errorf("line %q has %d fields, want 2", s, len(fields))
	}
	n, err := strconv.Atoi(fields[1])
	if err != nil {
		return Line{}, fmt.Errorf("quantity: %w", err)
	}
	if n < 1 {
		return Line{}, fmt.Errorf("quantity %d: %w", n, ErrBadQuantity)
	}
	return Line{SKU: fields[0], Qty: n}, nil
}
