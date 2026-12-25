Hints for this exercise, from far to near. Take one at a time.

## Find which call fails first

The failure happens on the first Add of a fresh Report. Read the panic
message in the test output, and see which line it points to.

## The zero Report has no storage ready

A `var r Report` has all fields at their zero values. Look at what Add
does with its field before it writes to it.

## Prepare the storage inside Add

At the top of Add, if the field has not been set up yet, create it
first. Err can stay as it is.
