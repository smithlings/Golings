// Package discount knows the discount codes of the shop.
package discount

import "fmt"

// discounts maps a discount code to a percentage.
var discounts = map[string]int{"SPRING10": 10, "STAFF": 30}

// WithDiscount returns the price after the discount for code.
func WithDiscount(cents int, code string) int {
	return cents - cents*discounts[code]/100
}

// Format writes an amount of cents the way the shop shows it: 3600 is "36.00".
func Format(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
