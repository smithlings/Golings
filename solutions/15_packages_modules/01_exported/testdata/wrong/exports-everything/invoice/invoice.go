// Wrong: billing compiles, and every package can now read the tax rate.

// Package invoice totals the lines of a customer invoice.
package invoice

// TaxRate is a percentage. It is an implementation detail: callers get it
// applied for them and cannot change it.
const TaxRate = 10

// Line is one item on an invoice.
type Line struct {
	Description string
	Cents       int
}

// Total returns the sum of the lines plus tax, in cents.
func Total(lines []Line) int {
	var sum int
	for _, l := range lines {
		sum += l.Cents
	}
	return sum + sum*TaxRate/100
}
