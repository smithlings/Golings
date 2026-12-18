Hints for this exercise, from far to near. Take one at a time.

## Same work, many times

Count the parses after fifty requests that start together. Then run the
test with the race detector and read which two lines it names.

## Check-then-act is not atomic

Every request that arrives before the first parse has finished sees that
there is no template yet, and parses its own. The check and the assignment
are separate steps, with nothing between them.

## Let the standard library do it once

Wrap the parse in a function that sync runs a single time and whose result
every later caller receives, and have the handler call that.
