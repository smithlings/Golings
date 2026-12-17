Hints for this exercise, from far to near. Take one at a time.

## Units are lost
The code compiles, but the numbers mean something other than what the names
suggest. Look at what a bare Duration of N counts.

## A Duration counts nanoseconds
Converting an int straight to a Duration gives that many nanoseconds, so 200
is not 200 milliseconds. Multiply by a unit constant instead. The Unix
seconds comparison in Expired also mixes units and loses precision.

## Let time do the parsing and the arithmetic
Use time.ParseDuration in ParseTimeout, which already rejects numbers without
a unit. In Backoff multiply by time.Millisecond, and in Expired compare
now.Sub(issued) with ttl.
