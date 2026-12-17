// Package invoice renders invoices as plain text.
package invoice

import (
	"fmt"
	"strings"

	"example.com/shop/money"
)

// Line is one item on an invoice.
type Line struct {
	Name  string
	Price int64
	Qty   int
}

// Invoice is a bill for one order.
type Invoice struct {
	Number   string
	Currency string
	Lines    []Line
	Discount int64
	Shipping int64
	TaxRate  int64 // percent
}

// Render returns the invoice as text.
func Render(inv Invoice) string {
	var b strings.Builder
	cur := inv.Currency
	fmt.Fprintf(&b, "Invoice %s\n", inv.Number)
	var subtotal int64
	for _, l := range inv.Lines {
		line := l.Price * int64(l.Qty)
		subtotal += line
		fmt.Fprintf(&b, "%-12s %3d x %s = %s\n", l.Name, l.Qty, money.Cents(l.Price, cur), money.Cents(line, cur))
	}
	fmt.Fprintf(&b, "Subtotal: %s\n", money.Cents(subtotal, cur))
	if inv.Discount > 0 {
		fmt.Fprintf(&b, "Discount: %s\n", money.Cents(-inv.Discount, cur))
	}
	net := subtotal - inv.Discount
	tax := net * inv.TaxRate / 100
	fmt.Fprintf(&b, "Net: %s\n", money.Cents(net, cur))
	fmt.Fprintf(&b, "Tax (%d%%): %s\n", inv.TaxRate, money.Cents(tax, cur))
	if inv.Shipping == 0 {
		fmt.Fprintf(&b, "Shipping: free (was %s)\n", money.Cents(499, cur))
	} else {
		fmt.Fprintf(&b, "Shipping: %s\n", money.Cents(inv.Shipping, cur))
	}
	fmt.Fprintf(&b, "Total: %s\n", money.Cents(net+tax+inv.Shipping, cur))
	return b.String()
}

// Summary is the one-line form used in the invoice list.
func Summary(inv Invoice, total int64) string {
	return inv.Number + " " + money.Cents(total, inv.Currency)
}

// Reminder is the text of a payment reminder.
func Reminder(inv Invoice, total, paid int64) string {
	return fmt.Sprintf("Invoice %s: %s of %s is still open.",
		inv.Number, money.Cents(total-paid, inv.Currency), money.Cents(total, inv.Currency))
}

// Credit is the text of a credit note.
func Credit(inv Invoice, amount int64) string {
	return fmt.Sprintf("Credit note for %s: %s", inv.Number, money.Cents(-amount, inv.Currency))
}
