// I AM NOT DONE

// Validation should report every problem at once, so the user can fix them
// in one round trip. errors.Join (Go 1.20) combines errors into one.
// errors.Is and errors.As look inside it, and its message puts each error
// on its own line. Join ignores nil values and returns nil when all of
// them are nil, so you can collect without checking:
//
//	var errs []error
//	errs = append(errs, checkA(), checkB())
//	return errors.Join(errs...)
//
// TODO:
//  1. Make Validate report every failed rule, including the ones after the
//     first.
package orders

import (
	"errors"
	"strings"
)

var (
	ErrMissingID = errors.New("order id is empty")
	ErrBadQty    = errors.New("quantity must be positive")
	ErrBadEmail  = errors.New("email has no @")
)

type Order struct {
	ID    string
	Qty   int
	Email string
}

func Validate(o Order) error {
	if o.ID == "" {
		return ErrMissingID
	}
	if o.Qty <= 0 {
		return ErrBadQty
	}
	if !strings.Contains(o.Email, "@") {
		return ErrBadEmail
	}
	return nil
}
