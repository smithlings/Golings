// Go code keeps the normal path at the left margin. Check for each problem,
// return as soon as you find one, and carry on unindented. A reader can then
// read the left edge of a function to see what it does when all goes well,
// and each error sits next to the check that produced it.
//
// Nesting each check inside the last does the opposite: the error for a
// check ends up far below it, and a branch with no else is hard to see.
// Open almost any function in $(go env GOROOT)/src/strconv or net/url for
// the usual shape.
//
// Both functions below hide a mistake in their nesting. Flatten them first, and
// see whether the mistakes are easier to find.
//
// Done when:
//
//   - Quote gives every Order in the test table its cost, or its error
//     (ErrNoCountry, ErrBadWeight, ErrTooHeavy or ErrNoRoute).
//   - Total adds up the orders that are not cancelled. At the first order that
//     has no quote, it stops and returns 0 and an error that wraps the one from
//     Quote and names the order, counted from 1, such as "order 2".
//   - No if is nested more than two deep, and no else block follows a branch that
//     ends in return or continue.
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
	for i, o := range orders {
		if o.Cancelled {
			continue
		}
		cost, err := Quote(o)
		if err != nil {
			return 0, fmt.Errorf("order %d: %w", i+1, err)
		}
		total += cost
	}
	return total, nil
}
