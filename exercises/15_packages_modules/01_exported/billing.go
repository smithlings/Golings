// I AM NOT DONE

// A package is a directory of .go files. Another package reaches into it
// only through exported names, the ones that start with a capital letter:
// functions, types, struct fields, methods, constants. Lower-case names are
// private to the package. There is no `public` keyword. The case of the
// first letter decides.
//
//	package geo
//	type Point struct{ X, Y float64; label string } // label stays private
//	func Distance(a, b Point) float64 { ... }        // callable as geo.Distance
//
// Ask yourself: Which names does billing need from invoice, and which should
// stay private?
//
// Done when: Due returns 737 cents (670 plus 10% tax) through the invoice
// package, and invoice exports only what billing.go uses: taxRate stays
// private. The code in billing.go is right as it is, so change only
// invoice/invoice.go.
package billing

import "github.com/smithlings/golings/exercises/15_packages_modules/01_exported/invoice"

// Due returns what a customer owes for an order of coffee and pastries.
func Due() int {
	lines := []invoice.Line{
		{Description: "flat white", Cents: 380},
		{Description: "croissant", Cents: 290},
	}
	return invoice.Total(lines)
}
