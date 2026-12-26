// Package checkout builds the messages shown during checkout.
package checkout

import (
	"fmt"

	"example.com/shop/money"
)

// Cart is what the customer is about to buy.
type Cart struct {
	Currency string
	Items    map[string]int64 // name to price in cents
	Voucher  int64
}

// Banner is shown above the cart.
func Banner(freeFrom, total int64) string {
	if total >= freeFrom {
		return "Free shipping on this order"
	}
	return fmt.Sprintf("Spend %s more for free shipping (orders over %s)",
		money.Cents(freeFrom-total, "EUR"), money.Cents(freeFrom, "EUR"))
}

// Voucher describes the effect of a voucher.
func Voucher(c Cart, total int64) string {
	if c.Voucher > total {
		return fmt.Sprintf("Voucher worth %s, %s will be lost", money.Cents(c.Voucher, c.Currency), money.Cents(c.Voucher-total, c.Currency))
	}
	return "Voucher: " + money.Cents(-c.Voucher, c.Currency)
}

// Price is the label on a product tile.
func Price(c Cart, name string) string {
	return money.Cents(c.Items[name], c.Currency)
}

// Sale is the label on a product tile during a sale.
func Sale(c Cart, name string, percent int64) string {
	was := c.Items[name]
	now := was - was*percent/100
	return fmt.Sprintf("%s (was %s, save %s)", money.Cents(now, c.Currency), money.Cents(was, c.Currency), money.Cents(was-now, c.Currency))
}

// Instalments describes paying in n parts.
func Instalments(total int64, n int, currency string) string {
	part := total / int64(n)
	last := total - part*int64(n-1)
	if last == part {
		return fmt.Sprintf("%d x %s", n, money.Cents(part, currency))
	}
	return fmt.Sprintf("%d x %s, then %s", n-1, money.Cents(part, currency), money.Cents(last, currency))
}

// Limits is shown when a card payment is refused.
func Limits(min, max int64) string {
	return fmt.Sprintf("Card payments from %s to %s (%s, %s)",
		money.Cents(min, "EUR"), money.Cents(max, "EUR"), money.Cents(min*110/100, "USD"), money.Cents(max*110/100, "USD"))
}
