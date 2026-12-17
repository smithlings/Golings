// Package checkout turns a cart into an order.
package checkout

import "example.com/shop/cart"

// Order is a paid cart.
type Order struct{ Cart cart.Cart }
