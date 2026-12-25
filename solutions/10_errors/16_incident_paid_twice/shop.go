// Ticket 3107, from the box office of a theatre, on Tuesday:
//
//	Two people have paid twice for the same seats, Mrs Brandt on Thursday and Mr Oduya on
//	Friday. Each of them got one order from us, and the bank took the money two times. We
//	gave it back. On Monday the button "Pay" got a new look, and since then you could click it
//	twice. That was repaired on Friday at noon, but Mr Oduya bought in the evening.
//
// The colleague on call has put what is known into payments.txt. Read it and the code, and fill in
// PREDICT.md first.
//
// Done when:
//
//   - Open(bank) returns a Shop. Its Checkout(cart) pays for a Cart and returns the Order, which
//     has the Number of the Payment at the bank.
//   - The bank takes the money for a cart once, however often it does not answer, and however often
//     the customer tries the same cart again. Orders has the cart once as well.
//   - When the bank does not answer, Checkout asks up to 3 times, and then returns an error that wraps
//     ErrNoAnswer. Most customers must not notice a slow bank.
//   - When the card is refused, Checkout returns an error that wraps ErrRefused at once.
//   - After each error the customer can put another card into the cart and try again.
//   - Everybody may buy as many carts as they like, also with the same card and for the same seats
//     on another evening.
//
// The seats of a cart do not change any more once Checkout was called. There is one Checkout at a time.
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
