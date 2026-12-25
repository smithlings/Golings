// Wrong: the loop goes on after an error, and the caller gets a total that is too low.

package quote

import (
	"errors"
	"fmt"
)

var (
	ErrNoCountry = errors.New("no destination country")
	ErrBadWeight = errors.New("weight must be positive")
	ErrTooHeavy  = errors.New("parcel over 30 kg")
	ErrNoRoute   = errors.New("no route to country")
)

// Order is a parcel to ship.
type Order struct {
	Country     string
	WeightGrams int
	Express     bool
	Cancelled   bool
}

type rate struct{ base, perKg int }

var rates = map[string]rate{
	"DE": {base: 499, perKg: 100},
	"FR": {base: 699, perKg: 150},
}

// Quote returns the shipping cost in cents: the country's base rate plus its
// rate for every started kilogram, doubled for express.
func Quote(o Order) (int, error) {
	if o.Country == "" {
		return 0, ErrNoCountry
	}
	if o.WeightGrams <= 0 {
		return 0, ErrBadWeight
	}
	if o.WeightGrams > 30000 {
		return 0, ErrTooHeavy
	}
	r, ok := rates[o.Country]
	if !ok {
		return 0, ErrNoRoute
	}
	cost := r.base + r.perKg*((o.WeightGrams+999)/1000)
	if o.Express {
		cost *= 2
	}
	return cost, nil
}

// Total returns the cost of all orders that were not cancelled.
func Total(orders []Order) (int, error) {
	total := 0
	var bad error
	for i, o := range orders {
		if o.Cancelled {
			continue
		}
		cost, err := Quote(o)
		if err != nil {
			bad = fmt.Errorf("order %d: %w", i+1, err)
			continue
		}
		total += cost
	}
	return total, bad
}
