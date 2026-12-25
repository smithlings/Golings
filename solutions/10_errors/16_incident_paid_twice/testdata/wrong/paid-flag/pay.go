// Wrong: the cart knows that it is paid, but each try before that has a new number.

package paidtwice

import "errors"

func (s *Shop) pay(cart *Cart) (int, error) {
	s.last++
	n := s.last
	var err error
	for range 3 {
		if err = s.bank.Pay(Payment{n, cart.Card, cart.cents}); err == nil {
			cart.number = n
			return n, nil
		}
		if !errors.Is(err, ErrNoAnswer) {
			break
		}
	}
	return 0, err
}
