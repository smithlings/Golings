// Package pricing shows prices.
package pricing

import "fmt"

// Format writes an amount of cents the way the shop shows it: 3600 is "36.00".
func Format(cents int) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}
