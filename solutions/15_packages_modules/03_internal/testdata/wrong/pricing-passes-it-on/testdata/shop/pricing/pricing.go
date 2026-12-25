// Wrong: the codes are internal, and pricing hands them to everybody again.

package pricing

import (
	"fmt"

	"example.com/shop/internal/discount"
)

// Format writes an amount of cents the way the shop shows it: 3600 is "36.00".
func Format(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

// WithDiscount returns the price after the discount for code.
func WithDiscount(cents int, code string) int {
	return discount.WithDiscount(cents, code)
}
