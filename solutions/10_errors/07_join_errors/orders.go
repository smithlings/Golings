// Validation should report every problem at once, so the user can fix them
// in one round trip. The errors package can combine several errors into
// one value that errors.Is and errors.As still look inside:
//
//	err := errors.Join(errA, errB)
//
// Done when: Validate reports every rule an Order fails, each one findable with
// errors.Is (ErrMissingID, ErrBadQty, ErrBadEmail), reports none of the
// rules that passed, and returns nil for a good order.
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
	var errs []error
	if o.ID == "" {
		errs = append(errs, ErrMissingID)
	}
	if o.Qty <= 0 {
		errs = append(errs, ErrBadQty)
	}
	if !strings.Contains(o.Email, "@") {
		errs = append(errs, ErrBadEmail)
	}
	return errors.Join(errs...)
}
