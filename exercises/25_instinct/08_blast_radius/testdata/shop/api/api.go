// Package api serves the shop's HTTP API.
package api

import (
	"example.com/shop/checkout"
	"example.com/shop/search"
)

// Server wires the handlers.
type Server struct {
	Orders []checkout.Order
	Index  search.Index
}
