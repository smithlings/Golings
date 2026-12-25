// Package money reads and writes amounts.
package money

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse reads an amount such as 12.30 as cents.
func Parse(s string) (int, error) { return strconv.Atoi(strings.Replace(s, ".", "", 1)) }

// Format writes cents as an amount.
func Format(cents int) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }
