// error is not special: it is a built-in interface with one method.
//
//	type error interface { Error() string }
//
// Any type with an Error() string method is an error, so an error can carry
// data as well as a message. The caller gets the data back with a type
// assertion. (The errors chapter shows errors.As, which also looks inside
// wrapped errors.)
//
// Read the compiler error: *RateLimitError is not an error yet.
// time.Duration prints itself.
//
// Done when: the package compiles, Take(0) returns a *RateLimitError whose
// message reads "rate limited: retry after 30s", and the caller can read
// RetryAfter from it.
package ratelimit

import (
	"fmt"
	"time"
)

type RateLimitError struct {
	RetryAfter time.Duration
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limited: retry after %v", e.RetryAfter)
}

// Take spends one request from the budget, or reports when to try again.
func Take(remaining int) error {
	if remaining <= 0 {
		return &RateLimitError{RetryAfter: 30 * time.Second}
	}
	return nil
}
