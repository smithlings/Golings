Hints for this exercise, from far to near. Take one at a time.

## Look at how cases are written

Compare the four case lines with the example in the header. Each case
here has its own line, and only one of them has a body.

## No fallthrough

In Go, a case with no body does nothing and the switch ends. It does not
continue into the next case the way it does in C.

## Join the values

One case line can hold several values separated by commas. Put the four
methods in one case with the return true.
