// I AM NOT DONE

// An interface value holds two things: a type and a value. It is nil
// only when both are empty. Store a nil *T in it and the interface now has a
// type, *T, so it is not nil, even though the pointer inside is.
//
//	var p *os.PathError = nil
//	var err error = p
//	fmt.Println(err == nil) // false
//
// This catches out functions that build a typed error in a variable and
// return it as error: the caller's "if err != nil" fires on success.
//
// TODO:
//  1. Run the exercise: a valid email still comes back as a non-nil error.
//  2. Fix Validate so the success path returns a true nil error. Keep the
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
