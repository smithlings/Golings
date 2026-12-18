// A signup form is checked field by field. A person who got three fields
// wrong should hear about all three at once, not fix one and meet the next.
// Validate does not do that yet.
//
// Done when: Validate returns nil for a good Form. Otherwise the error
// reports every bad field, one "field: reason" line each, and
// errors.Is(err, ErrRequired) or errors.Is(err, ErrTooLong) tells which
// kinds of mistake are among them.
package signup

import (
	"errors"
	"fmt"
)

// ErrRequired and ErrTooLong are the two kinds of mistake.
var (
	ErrRequired = errors.New("required")
	ErrTooLong  = errors.New("too long")
)

// Form is what the signup page sends.
type Form struct {
	Name  string
	Email string
	Bio   string
}

// Validate checks every field and reports every mistake.
func Validate(f Form) error {
	var errs []error
	if f.Name == "" {
		errs = append(errs, fmt.Errorf("name: %w", ErrRequired))
	} else if len(f.Name) > 40 {
		errs = append(errs, fmt.Errorf("name: %w", ErrTooLong))
	}
	if f.Email == "" {
		errs = append(errs, fmt.Errorf("email: %w", ErrRequired))
	}
	if len(f.Bio) > 200 {
		errs = append(errs, fmt.Errorf("bio: %w", ErrTooLong))
	}
	return errors.Join(errs...)
}
