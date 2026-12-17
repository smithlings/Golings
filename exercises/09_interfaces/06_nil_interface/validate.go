// I AM NOT DONE

// An interface value holds two things: a dynamic type and a value. It is
// nil only when both are empty, which is what the caller's
// "if err != nil" checks.
//
// Done when: Validate returns an error that is == nil for a valid email,
// and an error reading "email is required" for an empty one.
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
