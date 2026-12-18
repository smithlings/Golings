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
