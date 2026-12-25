Hints for this exercise, from far to near. Take one at a time.

## Ask the compiler

Run the go build line from the header, and look for "escapes to heap". Which of these lines
runs once for each line of the watch?

## Who still needs the point?

The point that parse makes goes into the list. So it lives longer than the call. Would a list
that holds the points themselves still need a separate place for each?

## All the way

If parse still returns a pointer and only the list has values, the point is made on the
heap first and copied afterwards. Follow it from the place where it is made to the place where
it stays.
