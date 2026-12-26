package paidtwice

import "errors"

var (
	// ErrRefused means that the bank does not take this card.
	ErrRefused = errors.New("card refused")
	// ErrNoAnswer means that the bank has not answered within 4 seconds.
	ErrNoAnswer = errors.New("no answer from the bank")
)

// Payment is what the bank gets from us.
type Payment struct {
	Number int
	Card   string
	Cents  int
}

// Bank is the program of our bank. payments.txt has a page of its manual.
type Bank interface {
	Pay(p Payment) error
}
