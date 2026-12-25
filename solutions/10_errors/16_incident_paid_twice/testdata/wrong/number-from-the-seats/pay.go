// Wrong: the number is made of the seats, so the same seats on another evening count as paid.

package paidtwice

import (
	"errors"
	"hash/crc32"
	"strings"
)

func (s *Shop) pay(cart *Cart) (int, error) {
	cart.number = int(crc32.ChecksumIEEE([]byte(strings.Join(cart.seats, "|"))))
	var err error
	for range 3 {
		if err = s.bank.Pay(Payment{cart.number, cart.Card, cart.cents}); err == nil {
			return cart.number, nil
		}
		if !errors.Is(err, ErrNoAnswer) {
			break
		}
	}
	return 0, err
}
