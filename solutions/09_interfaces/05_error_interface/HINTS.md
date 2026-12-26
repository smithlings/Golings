Hints for this exercise, from far to near. Take one at a time.

## Read the compiler error

It says which type is not an error, and which method is missing. Take is
already written.

## error is an interface with one method

A type becomes an error by having Error() string, nothing more. Take
returns a pointer, so the method must be available on the pointer type.

## Write Error on *RateLimitError

Return a string in the form "rate limited: retry after " followed by the
duration; a Duration prints as 30s on its own with the %v verb.
