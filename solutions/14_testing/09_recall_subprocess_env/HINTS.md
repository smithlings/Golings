Hints for this exercise, from far to near. Take one at a time.

## The same input gives a different list each time

Run the test a few times. The entries are all there, but their order
changes from call to call, which makes the comparison fail at random.

## Where does the order come from

Env builds its list by looping over a map. Go deliberately picks a
different starting point for each such loop, so the order cannot be
relied on.

## Fix the order before building the list

Take the keys, sort them, and build the entries in that sequence. The
slices and maps packages can turn the keys into a sorted slice in one
step.
