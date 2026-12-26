// Package prices asks the supplier what things cost.
package prices

import (
	"fmt"
	"strings"
)

// Fetch asks the supplier for the price of a product, in cents of the currency.
// It takes about a second.
type Fetch func(product, currency string) (int, error)

// Desk answers questions about prices.
type Desk struct {
	fetch   Fetch
	percent int            // what members pay less
	known   map[string]int // what the supplier said before
}

// New returns a Desk for all customers.
func New(fetch Fetch) *Desk {
	return &Desk{fetch: fetch, known: map[string]int{}}
}

// NewForMembers returns a Desk for members, who pay percent less.
func NewForMembers(fetch Fetch, percent int) *Desk {
	return &Desk{fetch: fetch, percent: percent}
}

// Price returns what the customer pays for product, in cents of the currency.
func (d *Desk) Price(product, currency string) (int, error) {
	if cents, ok := d.known[product]; ok {
		return d.reduce(cents), nil
	}
	cents, err := d.fetch(product, currency)
	if err != nil {
		return 0, fmt.Errorf("price of %s: %w", product, err)
	}
	d.known[product] = cents
	return d.reduce(cents), nil
}

func (d *Desk) reduce(cents int) int {
	return cents - cents*d.percent/100
}

// Known returns the price of each product that we need not ask for again.
func (d *Desk) Known() map[string]int {
	return d.known
}

// Count returns how many prices are known. It is 0 for a new Desk.
func (d *Desk) Count() int {
	return len(d.known)
}

// Forget drops the prices of all products whose name starts with prefix, so that
// they are asked for again. Forget("") drops them all.
func (d *Desk) Forget(prefix string) {
	for p := range d.known {
		if strings.HasPrefix(p, prefix) {
			delete(d.known, p)
		}
	}
}
