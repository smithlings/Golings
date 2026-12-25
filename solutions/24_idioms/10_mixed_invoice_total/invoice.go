// invoice turns a shop order into a priced invoice. It has five files and
// they mostly read the way Go is usually written; some spots do not. The
// test names the habits it checks, and every one of them is in this
// chapter: a result thrown away, nested checks, a hand-counted loop, error
// strings that do not fit in a chain or lose their cause.
//
// One habit is new. Callers see an exported name with its package in
// front, so the package name is part of the name: the standard library has
// bufio.Reader, not bufio.BufioReader, and http.Server, not
// http.HTTPServer. A field is read after its value, so the same goes for
// fields and their type.
//
// Not everything unusual here is wrong. Judge each spot before you change
// it, and leave alone what already reads well.
//
// Done when:
//
//   - Build gives every order and discount code in the test table its listed
//     Total.
//   - For a bad order, errors.Is matches its error to ErrEmptyOrder,
//     ErrBadQuantity, ErrUnknownSKU or ErrUnknownCode.
//   - The Catalog from ReadCatalog gives the listed SKUs and Price. A bad
//     catalog gives an error that errors.Is matches in the same way.
//   - ExampleInvoice_Print prints its output.
//   - The idiom check finds nothing.
package invoice

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// TaxRate is the VAT added to every invoice, in percent.
const TaxRate = 19

var (
	ErrUnknownSKU  = errors.New("unknown SKU")
	ErrBadQuantity = errors.New("quantity must be at least 1")
	ErrEmptyOrder  = errors.New("order has no lines")
)

// Invoice is a priced order.
type Invoice struct {
	Number   string
	Customer string
	Items    []Item
	Discount int // percent taken off the subtotal
}

// Item is an order line with the unit price it was sold at.
type Item struct {
	Line
	UnitPrice int // cents
}

// Amount is the unit price times the quantity, in cents.
func (it Item) Amount() int {
	return it.UnitPrice * it.Qty
}

// Build prices an order against cat. The order has one line per item, as
// ParseLine reads it; blank lines and lines starting with # are skipped,
// and a SKU that appears twice is billed once with the quantities added.
// code is a discount code, or "" for none.
func Build(number, customer, order string, cat *Catalog, code string) (Invoice, error) {
	pct, err := discountFor(code)
	if err != nil {
		return Invoice{}, err
	}
	inv := Invoice{Number: number, Customer: customer, Discount: pct}
	for i, text := range strings.Split(order, "\n") {
		text = strings.TrimSpace(text)
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		l, err := ParseLine(text)
		if err != nil {
			return Invoice{}, fmt.Errorf("line %d: %w", i+1, err)
		}
		price, ok := cat.Price(l.SKU)
		if !ok {
			return Invoice{}, fmt.Errorf("line %d: %s: %w", i+1, l.SKU, ErrUnknownSKU)
		}
		inv.Items = merge(inv.Items, Item{Line: l, UnitPrice: price})
	}
	if len(inv.Items) == 0 {
		return Invoice{}, ErrEmptyOrder
	}
	return inv, nil
}

// merge adds it to items, or adds its quantity to the item with the same
// SKU if there is one.
func merge(items []Item, it Item) []Item {
	i := slices.IndexFunc(items, func(x Item) bool { return x.SKU == it.SKU })
	if i < 0 {
		return append(items, it)
	}
	items[i].Qty += it.Qty
	return items
}

// Subtotal is the sum of the items, before discount and tax.
func (inv Invoice) Subtotal() int {
	sum := 0
	for _, it := range inv.Items {
		sum += it.Amount()
	}
	return sum
}

// DiscountAmount is what the discount takes off the subtotal, rounded to the
// nearest cent.
func (inv Invoice) DiscountAmount() int {
	return percent(inv.Subtotal(), inv.Discount)
}

// Tax is the VAT on the discounted subtotal, rounded to the nearest cent.
func (inv Invoice) Tax() int {
	return percent(inv.Subtotal()-inv.DiscountAmount(), TaxRate)
}

// Total is what the customer pays, in cents.
func (inv Invoice) Total() int {
	return inv.Subtotal() - inv.DiscountAmount() + inv.Tax()
}

// percent returns pct percent of cents, rounded half up.
func percent(cents, pct int) int {
	return (cents*pct + 50) / 100
}
