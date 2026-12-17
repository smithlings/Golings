Hints for this exercise, from far to near. Take one at a time.

## Look at what happens to the result of Close

Run the tests and see which ones fail. Then look at where the Close error
ends up.

## defer w.Close() drops its error

The deferred call's result is discarded, so a failure while flushing
is never seen. A deferred function can change a named result, though,
after return has set it.

## Name the result and join in a deferred function

Give the result a name, and defer a function that sets it to errors.Join
of itself and the Close error. That keeps both errors and is nil when
neither failed.
