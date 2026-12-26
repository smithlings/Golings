package signup

import (
	"errors"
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

// FieldError is one mistake in one field.
type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Err.Error() }
func (e *FieldError) Unwrap() error { return e.Err }

// Validate checks every field and reports every mistake.
func Validate(f Form) error {
	var errs []error
	if f.Name == "" {
		errs = append(errs, &FieldError{"name", ErrRequired})
	} else if len(f.Name) > 40 {
		errs = append(errs, &FieldError{"name", ErrTooLong})
	}
	if f.Email == "" {
		errs = append(errs, &FieldError{"email", ErrRequired})
	}
	if len(f.Bio) > 200 {
		errs = append(errs, &FieldError{"bio", ErrTooLong})
	}
	return errors.Join(errs...)
}

// Fields returns the reason for each bad field, for the JSON answer.
func Fields(err error) map[string]string {
	out := map[string]string{}
	var walk func(error)
	walk = func(e error) {
		switch e := e.(type) {
		case *FieldError:
			out[e.Field] = e.Err.Error()
		case interface{ Unwrap() []error }:
			for _, c := range e.Unwrap() {
				walk(c)
			}
		case interface{ Unwrap() error }:
			walk(e.Unwrap())
		}
	}
	walk(err)
	return out
}
