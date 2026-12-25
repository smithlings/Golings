// Wrong: another card gets a new number, though the first one may have paid without an answer.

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
	if cart.number == 0 || cart.numberCard != cart.Card {
		cart.numberCard = cart.Card
		s.last++
		cart.number = s.last
	}
	return Payment{Number: cart.number, Card: cart.Card, Cents: cart.cents}
}
