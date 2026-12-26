// Sound: the next try after a refused card takes a new number. The manual says in 3.2 that nothing was taken for the old one.

package paidtwice

import (
	"errors"
	"fmt"
	"slices"
)

// Order is what a customer has bought. The box office prints the tickets from it.
type Order struct {
	Number int
	Seats  []string
	Cents  int
}

// Shop sells seats.
type Shop struct {
	bank   Bank
	last   int // the newest payment number
	orders []Order
}

// Open returns a shop that is paid through bank.
func Open(bank Bank) *Shop { return &Shop{bank: bank} }

// Checkout pays for a cart and returns its order. The page calls it when somebody presses "Pay".
func (s *Shop) Checkout(cart *Cart) (Order, error) {
	if len(cart.seats) == 0 {
		return Order{}, errors.New("checkout: the cart is empty")
	}
	if i := slices.IndexFunc(s.orders, func(o Order) bool { return o.Number == cart.number }); i >= 0 {
		return s.orders[i], nil // the customer pressed once more
	}
	number, err := s.pay(cart)
	if err != nil {
		return Order{}, fmt.Errorf("checkout: %w", err)
	}
	order := Order{Number: number, Seats: slices.Clone(cart.seats), Cents: cart.cents}
	s.orders = append(s.orders, order)
	return order, nil
}

// Orders returns all orders, the oldest first.
func (s *Shop) Orders() []Order { return slices.Clone(s.orders) }
