// Sound: the shop remembers the number and the order for each cart.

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
			break // another try would get the same answer
		}
	}
	return 0, err
}

func (s *Shop) newPayment(cart *Cart) Payment {
	if s.number[cart] == 0 {
		s.number[cart] = len(s.number) + 1
	}
	return Payment{Number: s.number[cart], Card: cart.Card, Cents: cart.cents}
}
