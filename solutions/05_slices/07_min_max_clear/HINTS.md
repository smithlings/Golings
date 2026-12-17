Hints for this exercise, from far to near. Take one at a time.

## Two separate bugs

Check Clamp with a value above hi, by hand. For Reset, think about what
assigning to a parameter changes.

## What goes wrong

When v is above hi, the second branch returns the wrong bound. In Reset,
the assignment only changes the function's own copy of the slice header,
so the caller sees nothing.

## Use the built-ins

Clamp is the larger of v and lo, limited to at most hi, so it fits in one
line with min and max. For Reset, the built-in that zeroes every element
works on the shared array.
