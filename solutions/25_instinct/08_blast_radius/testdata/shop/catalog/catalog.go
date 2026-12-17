// Package catalog lists the products the shop sells.
package catalog

import "example.com/shop/money"

// Product is one item for sale.
type Product struct {
	SKU   string
	Price money.Cents
}
