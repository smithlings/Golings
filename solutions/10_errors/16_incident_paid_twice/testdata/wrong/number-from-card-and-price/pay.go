// Wrong: the number is made of the card and the amount, so two honest purchases look like one.

package paidtwice

import (
	"errors"
	"strconv"
)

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
	card, _ := strconv.Atoi(cart.Card)
	return Payment{Number: card*1_000_000 + cart.cents, Card: cart.Card, Cents: cart.cents}
}
