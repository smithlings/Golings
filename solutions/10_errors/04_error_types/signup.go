// When callers need more than "which condition" (which field, which line,
// which status code), return a type that implements error and carries it.
//
// To get it back out of a wrapped chain, a type assertion err.(*T) is not
// enough: it only looks at the outer error. errors.As walks the chain, and
// since Go 1.26 errors.AsType does the same without a target variable:
//
//	if pe, ok := errors.AsType[*fs.PathError](err); ok {
//		fmt.Println(pe.Path)
//	}
//
// Use a pointer receiver for Error() and return &FieldError{...}, then ask
// for *FieldError.
//
// TODO:
//  1. Fix BadField so it finds a *FieldError even when it is wrapped.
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
