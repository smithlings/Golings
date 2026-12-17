// I AM NOT DONE

// An interface value holds two things: a dynamic type and a value. It is
// nil only when both are empty, which is what the caller's
// "if err != nil" checks.
//
// A function that returns error says "no error" with a plain nil:
//
//	if ok {
//		return nil
//	}
//	return &ParseError{Line: n}
//
// TODO:
//  1. Fix Validate so the success path returns a true nil error. Keep the
//     *ValidationError for the failure path.
package validate

type ValidationError struct {
	Field string
}

func (e *ValidationError) Error() string {
	return e.Field + " is required"
}

func Validate(email string) error {
	var err *ValidationError
	if email == "" {
		err = &ValidationError{Field: "email"}
	}
	return err
}
