// Wrong: NewLine is one more exported name, and billing.go had to change for it.

package invoice

// taxRate is a percentage. It is an implementation detail: callers get it
// applied for them and cannot change it.
const taxRate = 10

// Line is one item on an invoice.
type Line struct {
	description string
	cents       int
}

// NewLine returns a line.
func NewLine(description string, cents int) Line {
	return Line{description, cents}
}

// Total returns the sum of the lines plus tax, in cents.
func Total(lines []Line) int {
	var sum int
	for _, l := range lines {
		sum += l.cents
	}
	return sum + sum*taxRate/100
}
