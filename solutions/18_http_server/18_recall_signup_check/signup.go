// POST /signup checks a sign-up form and answers 422 with a plain-text list
// of what is wrong, or 201 when the form is fine. People with a form that
// has several mistakes fix one, resubmit, and are told about the next one,
// round after round.
//
// Done when:
//
//   - Validate returns nil for a good Form.
//   - For a bad one, errors.Is finds each of ErrNoName, ErrBadEmail and
//     ErrTooYoung that applies, and none that does not.
//   - Handler answers 201 for a good form.
//   - Handler answers 422 for a bad one, with one line per problem in the
//     body.
package signup

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

var (
	ErrNoName   = errors.New("name is required")
	ErrBadEmail = errors.New("email must contain @")
	ErrTooYoung = errors.New("age must be at least 13")
)

// Form is what the sign-up page posts.
type Form struct {
	Name  string
	Email string
	Age   int
}

// Validate reports what is wrong with f.
func Validate(f Form) error {
	var errs []error
	if strings.TrimSpace(f.Name) == "" {
		errs = append(errs, ErrNoName)
	}
	if !strings.Contains(f.Email, "@") {
		errs = append(errs, ErrBadEmail)
	}
	if f.Age < 13 {
		errs = append(errs, ErrTooYoung)
	}
	return errors.Join(errs...)
}

// Handler serves POST /signup.
func Handler(w http.ResponseWriter, r *http.Request) {
	age, _ := strconv.Atoi(r.PostFormValue("age"))
	form := Form{Name: r.PostFormValue("name"), Email: r.PostFormValue("email"), Age: age}
	if err := Validate(form); err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}
	w.WriteHeader(http.StatusCreated)
}
