// A signup form checks every field and wants to show all the problems at
// once, not just the first. Report collects the errors found for each
// field, and Err wraps them into a single error that still matches the
// sentinel errors with errors.Is. The zero Report is ready to use, so
// handlers declare `var r Report` and start adding.
//
// Something learned in an earlier chapter is wrong in this code, so the
// first problem a handler reports takes the whole request down.
//
// Done when: Report's Add and Err work on a zero Report. Err is nil when
// nothing was added. Otherwise it matches every added error, such as
// ErrRequired and ErrTooLong, with errors.Is and lists the fields in
// alphabetical order.
package form

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

var (
	ErrRequired = errors.New("required")
	ErrTooLong  = errors.New("too long")
)

// Report holds the errors found for each field of a form.
type Report struct {
	byField map[string][]error
}

// Add records err against field.
func (r *Report) Add(field string, err error) {
	if r.byField == nil {
		r.byField = make(map[string][]error)
	}
	r.byField[field] = append(r.byField[field], err)
}

// Err returns nil when no error was added, or one error naming each field.
func (r *Report) Err() error {
	var all []error
	for _, field := range slices.Sorted(maps.Keys(r.byField)) {
		for _, err := range r.byField[field] {
			all = append(all, fmt.Errorf("%s: %w", field, err))
		}
	}
	return errors.Join(all...)
}
