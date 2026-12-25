// When callers need more than "which condition" (which field, which line,
// which status code), return a type that implements error and carries it.
//
// Callers often get such an error wrapped in others, so a plain type
// assertion on it may not be enough. The errors package can search the
// whole chain for a type, which stands in square brackets:
//
//	pathErr, ok := errors.AsType[*fs.PathError](err)
//
// Older code declares the variable first: var pathErr *fs.PathError, and then
// ok := errors.As(err, &pathErr).
//
// Done when: BadField returns the field of a *FieldError found anywhere in
// the error chain Validate returns, and "" for an unrelated error.
package signup

import (
	"errors"
	"fmt"
	"strings"
)

type FieldError struct {
	Field  string
	Reason string
}

func (e *FieldError) Error() string { return e.Field + ": " + e.Reason }

func Validate(email string, age int) error {
	if !strings.Contains(email, "@") {
		return fmt.Errorf("signup %q: %w", email, &FieldError{Field: "email", Reason: "missing @"})
	}
	if age < 13 {
		return fmt.Errorf("signup %q: %w", email, &FieldError{Field: "age", Reason: "under 13"})
	}
	return nil
}

// BadField reports which field failed validation, or "" when err is not a
// validation error.
func BadField(err error) string {
	if fe, ok := errors.AsType[*FieldError](err); ok {
		return fe.Field
	}
	return ""
}
