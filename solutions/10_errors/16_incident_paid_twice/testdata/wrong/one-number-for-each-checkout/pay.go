// Wrong: the three tries share a number, and the next Checkout of the same cart gets a new one.

package paidtwice

import "errors"

const tries = 3

// pay takes the money for a cart and returns the number of the payment.
func (s *Shop) pay(cart *Cart) (int, error) {
	var err error
	p := s.newPayment(cart)
	for range tries {
		if err = s.bank.Pay(p); err == nil {
			return p.Number, nil
		}
		if !errors.Is(err, ErrNoAnswer) {
			break // another try would get the same answer
		}
	}
	return 0, err
}

func (s *Shop) newPayment(cart *Cart) Payment {
	s.last++
	return Payment{Number: s.last, Card: cart.Card, Cents: cart.cents}
}
