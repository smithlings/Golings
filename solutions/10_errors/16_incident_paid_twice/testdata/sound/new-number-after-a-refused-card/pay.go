// Sound: the next try after a refused card takes a new number. The manual says in 3.2 that nothing was taken for the old one.

package paidtwice

import "errors"

const tries = 3

// pay takes the money for a cart and returns the number of the payment.
func (s *Shop) pay(cart *Cart) (int, error) {
	var err error
	for range tries {
		p := s.newPayment(cart)
		if err = s.bank.Pay(p); err == nil {
			return p.Number, nil
		}
		if !errors.Is(err, ErrNoAnswer) {
			cart.number = 0 // no money was taken
			break
		}
	}
	return 0, err
}

func (s *Shop) newPayment(cart *Cart) Payment {
	if cart.number == 0 {
		s.last++
		cart.number = s.last
	}
	return Payment{Number: cart.number, Card: cart.Card, Cents: cart.cents}
}
