// Sound: the shop remembers the number and the order for each cart.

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
	number map[*Cart]int // of the payment
	done   map[*Cart]Order
	orders []Order
}

// Open returns a shop that is paid through bank.
func Open(bank Bank) *Shop {
	return &Shop{bank: bank, number: map[*Cart]int{}, done: map[*Cart]Order{}}
}

// Checkout pays for a cart and returns its order. The page calls it when somebody presses "Pay".
func (s *Shop) Checkout(cart *Cart) (Order, error) {
	if len(cart.seats) == 0 {
		return Order{}, errors.New("checkout: the cart is empty")
	}
	if order, ok := s.done[cart]; ok {
		return order, nil
	}
	number, err := s.pay(cart)
	if err != nil {
		return Order{}, fmt.Errorf("checkout: %w", err)
	}
	order := Order{Number: number, Seats: slices.Clone(cart.seats), Cents: cart.cents}
	s.orders = append(s.orders, order)
	s.done[cart] = order
	return order, nil
}

// Orders returns all orders, the oldest first.
func (s *Shop) Orders() []Order { return slices.Clone(s.orders) }
