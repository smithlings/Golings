// Package prices asks the supplier what things cost.
package prices

import "fmt"

// Fetch asks the supplier for the price of a product, in cents of the currency.
// It takes about a second.
type Fetch func(product, currency string) (int, error)

// Desk answers questions about prices.
type Desk struct {
	fetch   Fetch
	percent int // what members pay less
}

// New returns a Desk for all customers.
func New(fetch Fetch) *Desk {
	return &Desk{fetch: fetch}
}

// NewForMembers returns a Desk for members, who pay percent less.
func NewForMembers(fetch Fetch, percent int) *Desk {
	return &Desk{fetch: fetch, percent: percent}
}

// Price returns what the customer pays for product, in cents of the currency.
func (d *Desk) Price(product, currency string) (int, error) {
	cents, err := d.fetch(product, currency)
	if err != nil {
		return 0, fmt.Errorf("price of %s: %w", product, err)
	}
	return d.reduce(cents), nil
}

func (d *Desk) reduce(cents int) int {
	return cents - cents*d.percent/100
}
