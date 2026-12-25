// I AM NOT DONE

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

// Item is one line on a till receipt. Cents is the unit price.
type Item struct {
	Name  string
	Qty   int
	Cents int
}

// Receipt renders items as a plain-text receipt.
func Receipt(items []Item) string {
	return ""
}
