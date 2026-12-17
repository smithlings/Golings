// Package plugins loads optional features for their side effects.
package plugins

import (
	_ "example.com/shop/catalog" // registers product hooks in init
)
