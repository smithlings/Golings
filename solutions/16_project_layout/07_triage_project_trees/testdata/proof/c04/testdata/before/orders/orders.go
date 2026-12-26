package orders

import (
	"errors"

	"example.org/bakery/mail"
)

// Order is what a customer wants to have baked.
type Order struct {
	Customer string
	Items    []string
}

var outbox []string

func Place(o Order) error {
	if len(o.Items) == 0 {
		return errors.New("an order without items")
	}
	outbox = append(outbox, mail.Receipt(o.Customer, len(o.Items)))
	return nil
}
