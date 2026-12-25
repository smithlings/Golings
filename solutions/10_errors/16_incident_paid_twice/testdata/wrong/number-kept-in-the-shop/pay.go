// Wrong: the shop keeps the number until something is paid, so the next customer gets it.

package paidtwice

import "errors"

const tries = 3

// pay takes the money for a cart and returns the number of the payment.
func (s *Shop) pay(cart *Cart) (int, error) {
	var err error
	for range tries {
		p := s.newPayment(cart)
		if err = s.bank.Pay(p); err == nil {
			s.open = 0
			return p.Number, nil
		}
		if !errors.Is(err, ErrNoAnswer) {
			break // another try would get the same answer
		}
	}
	return 0, err
}

func (s *Shop) newPayment(cart *Cart) Payment {
	if s.open == 0 {
		s.last++
		s.open = s.last
	}
	return Payment{Number: s.open, Card: cart.Card, Cents: cart.cents}
}
