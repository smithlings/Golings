// This exercise comes in three stages. Each stage adds tests, and the
// runner shows the next one only once the current one passes. After each
// stage it prints how many lines you changed, next to what the reference
// changed. Write stage 1 the way you would at work, without guessing what
// comes next.
//
// Done when:
//
//   - Receipt prints one line per Item, "<qty> x <name>  <amount>", where
//     amount is qty times the unit price.
//   - The last line is "Total  <amount>".
//   - Amounts are euros with two decimals: 1250 cents is "12.50".
//   - Stages 2 and 3 follow. The runner shows them when you get there.
package stagedreceipt

import (
	"fmt"
	"strings"
)

// Item is one line on a till receipt. Cents is the unit price.
type Item struct {
	Name  string
	Qty   int
	Cents int
}

// Receipt renders items as a plain-text receipt.
func Receipt(items []Item) string {
	var b strings.Builder
	total := 0
	for _, it := range items {
		amount := it.Qty * it.Cents
		total += amount
		fmt.Fprintf(&b, "%d x %s  %s\n", it.Qty, it.Name, formatCents(amount))
	}
	fmt.Fprintf(&b, "Total  %s\n", formatCents(total))
	return b.String()
}

// ReceiptCSV renders items as CSV for the accounts export, with a header
// row and the total as the last row.
func ReceiptCSV(items []Item) string {
	var b strings.Builder
	b.WriteString("item,qty,amount\n")
	total := 0
	for _, it := range items {
		amount := it.Qty * it.Cents
		total += amount
		fmt.Fprintf(&b, "%s,%d,%s\n", it.Name, it.Qty, formatCents(amount))
	}
	fmt.Fprintf(&b, "total,,%s\n", formatCents(total))
	return b.String()
}

// formatCents writes 1250 as "12.50" and -50 as "-0.50".
func formatCents(c int) string {
	sign := ""
	if c < 0 {
		sign, c = "-", -c
	}
	return fmt.Sprintf("%s%d.%02d", sign, c/100, c%100)
}
