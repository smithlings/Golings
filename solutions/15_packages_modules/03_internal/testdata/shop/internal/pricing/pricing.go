// Package pricing applies the shop's discount codes. The codes change every
// season, so no other module may depend on them.
package pricing

var discounts = map[string]int{"SPRING10": 10, "STAFF": 30}

// WithDiscount returns cents after applying code, if the code exists.
func WithDiscount(cents int, code string) int {
	return cents - cents*discounts[code]/100
}
