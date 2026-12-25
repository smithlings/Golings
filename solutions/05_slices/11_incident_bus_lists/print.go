package buslists

import (
	"fmt"
	"strings"
)

// Print returns the list that the driver gets on paper.
func Print(bus Bus) string {
	// A strings.Builder collects a text piece by piece. Fprintf writes into it, and String
	// returns the whole.
	var b strings.Builder
	fmt.Fprintf(&b, "Bus %d, %d people, %d seats free\n", bus.Number, len(bus.List), bus.Places-len(bus.List))
	for i, p := range bus.List {
		// %3d fills up to 3 places on the left, %-10s to 10 on the right. %.2f has 2 decimals.
		fmt.Fprintf(&b, "%3d  %-10s %s\n", i+1, p.Name, p.Stop)
	}
	return b.String()
}
