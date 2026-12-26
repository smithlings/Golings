// Package money formats amounts of money.
package money

import "fmt"

// Format renders cents in currency: Format("EUR", 1999) is "19.99 EUR".
func Format(currency string, cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%d.%02d %s", sign, cents/100, cents%100, currency)
}
