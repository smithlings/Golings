// Package search finds products by name.
package search

import "example.com/shop/catalog"

// Index maps a word to products.
type Index map[string][]catalog.Product
