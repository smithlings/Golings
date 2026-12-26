Hints for this exercise, from far to near. Take one at a time.

## Write the table before you touch ports.go

Put one case in the table for each line of the spec, including the
three error cases. Then run it and see which one fails against the real
code.

## One failing case points at the bug

The failing case lists the wrong ports for a range. Look at how
ParseRange builds the list, and compare it with the spec's statement
about the ends.

## Fix the loop bound, then check the mutants

Both ends are included, so the loop must run through the last port too.
After that, add cases until none of the four broken copies passes: one
checks the range ends, one the error for start after end, one a single
port without a dash, one text that is not a number.
