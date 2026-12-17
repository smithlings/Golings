// Package report sums the day's takings.
package report

import "example.com/shop/money"

// Daily is one day's total.
type Daily struct{ Total money.Cents }
