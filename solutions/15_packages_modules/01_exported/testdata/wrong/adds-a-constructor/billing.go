package billing

import "github.com/smithlings/golings/solutions/15_packages_modules/01_exported/invoice"

// Due returns what a customer owes for an order of coffee and pastries.
func Due() int {
	lines := []invoice.Line{
		invoice.NewLine("flat white", 380),
		invoice.NewLine("croissant", 290),
	}
	return invoice.Total(lines)
}
