// Package invoice totals the lines of a customer invoice.
package invoice

// taxRate is a percentage. It is an implementation detail: callers get it
// applied for them and cannot change it.
const taxRate = 10

// Line is one item on an invoice.
type Line struct {
	description string
	cents       int
}

// total returns the sum of the lines plus tax, in cents.
func total(lines []Line) int {
	var sum int
	for _, l := range lines {
		sum += l.cents
	}
	return sum + sum*taxRate/100
}
