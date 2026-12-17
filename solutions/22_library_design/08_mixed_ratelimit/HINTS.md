Hints for this exercise, from far to near. Take one at a time.

## Middleware only reports what Take decides

The 500 and the wrong counts come from limiter.go, not middleware.go. Run
the tests and see which of them fail before you read any middleware code.

## Two promises of the zero value are broken

A zero Limiter is supposed to allow DefaultRate events a second, and the
errors it returns are supposed to be found with errors.Is. Check where
limits turns Rate into a number, and how Take builds its error.

## Apply the default and wrap the sentinel

Rate must fall back to DefaultRate when it is zero, the same way Burst falls
back to the rate. Take's error has to keep ErrLimited in its chain, which a
plain text formatting verb does not do.
