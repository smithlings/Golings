Hints for this exercise, from far to near. Take one at a time.

## Compare what the test expects with what it gets

The list shows a time, and it is not the one the test's clock returns. It
looks like the current time of the machine running the test.

## Who reads the clock?

NewApp receives now, a function that returns the time to use. Look for a
place in the handlers that gets the time some other way.

## Call now

In the POST handler, replace time.Now() with a call to now. The handler is
a closure inside NewApp, so now is in scope.
