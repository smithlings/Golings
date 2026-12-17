package invoice

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// InvoiceLine is one line of an order: a SKU and how many of it.
type InvoiceLine struct {
	LineSKU string
	LineQty int
}

// String returns the line the way ParseInvoiceLine reads it.
func (l InvoiceLine) String() string {
	return l.LineSKU + " " + strconv.Itoa(l.LineQty)
}

// ParseInvoiceLine reads "SKU QTY", such as "MUG-01 3". Any run of spaces
// or tabs separates the two.
func ParseInvoiceLine(s string) (InvoiceLine, error) {
	fields := strings.Fields(s)
	switch len(fields) {
	case 0:
		return InvoiceLine{}, errors.New("empty line")
	case 1:
		return InvoiceLine{}, fmt.Errorf("Line %q has no quantity.", s)
	case 2:
	default:
		return InvoiceLine{}, fmt.Errorf("line %q has %d fields, want 2", s, len(fields))
	}
	n, err := strconv.Atoi(fields[1])
	if err != nil {
		return InvoiceLine{}, fmt.Errorf("Failed to read quantity: %v", err)
	}
	return InvoiceLine{LineSKU: fields[0], LineQty: n}, nil
}
