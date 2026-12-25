Hints for this exercise, from far to near. Take one at a time.

## Measure how long the office waits

The test prints how much time went by until the answer. Compare that with the number in
the request, for a call with 5 seconds and for one with 0.

## Only one of the two numbers has a unit

The half minute is written as `30 * time.Second`. Look at the line that makes a wait out of
the number in the request, and ask: 5 of what?

## What a Duration counts

A time.Duration is a number of nanoseconds. A conversion takes the number as it is, so
a request for 5 seconds waits 5 nanoseconds. Multiply by the unit after the
conversion.
