// error is not special: it is a built-in interface with one method.
//
//	type error interface { Error() string }
//
// Any type with an Error() string method is an error, so an error can carry
// data as well as a message. The caller gets the data back with a type
// assertion. (The errors chapter shows errors.As, which also looks inside
// wrapped errors.)
//
//	type NotFoundError struct{ Path string }
//	func (e *NotFoundError) Error() string { return e.Path + ": not found" }
//
// TODO:
//  1. Read the compiler error: *RateLimitError is not an error yet.
//  2. Give it an Error method so the message reads
//     "rate limited: retry after 30s" (time.Duration prints itself).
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
