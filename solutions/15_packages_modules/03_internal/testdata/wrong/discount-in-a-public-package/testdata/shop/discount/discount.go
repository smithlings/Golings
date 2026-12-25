// Wrong: other teams can import shop/discount, and only something else is internal.

// Package discount knows the discount codes of the shop.
package discount

// discounts maps a discount code to a percentage.
var discounts = map[string]int{"SPRING10": 10, "STAFF": 30}

// WithDiscount returns the price after the discount for code.
func WithDiscount(cents int, code string) int {
	return cents - cents*discounts[code]/100
}
