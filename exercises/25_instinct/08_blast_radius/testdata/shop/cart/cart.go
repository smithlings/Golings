// Package cart holds what a customer is about to buy.
package cart

import (
	"example.com/shop/catalog"
	"example.com/shop/money"
)

// Cart is a list of products.
type Cart struct{ Items []catalog.Product }

// Total sums the prices.
func (c Cart) Total() money.Cents {
	var t money.Cents
	for _, p := range c.Items {
		t += p.Price
	}
	return t
}
