// I AM NOT DONE

// When callers need more than "which condition" (which field, which line,
// which status code), return a type that implements error and carries it.
//
// errors.As finds such a type anywhere in a wrapped chain, and since
// Go 1.26 errors.AsType does the same without a target variable. The type
// can be an interface too:
//
//	if ne, ok := errors.AsType[net.Error](err); ok && ne.Timeout() {
//		retry()
//	}
//
// Done when: BadField returns the field of a *FieldError found anywhere in
// the error chain Validate returns, and "" for an unrelated error.
package signup

import (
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
	if fe, ok := err.(*FieldError); ok {
		return fe.Field
	}
	return ""
}
