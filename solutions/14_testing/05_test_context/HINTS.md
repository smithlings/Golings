Hints for this exercise, from far to near. Take one at a time.

## The cleanup complains the worker is still running

The test starts the worker with a context that nothing ever cancels, so
Start's goroutine keeps waiting for jobs after the test ends.

## The test has a context that ends with it

The testing.T value can return a context that is cancelled when the test
is finishing, just before the cleanup functions run. A worker started with
it sees ctx.Done and stops.

## Pass t.Context() to Start

Use it in place of the context variable and delete the variable. The
unused context import then goes too.
