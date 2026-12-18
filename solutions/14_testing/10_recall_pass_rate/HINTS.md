Hints for this exercise, from far to near. Take one at a time.

## Only the extremes survive

Work PassRate(3, 4) by hand in the order the code evaluates it, and write
down the type of every intermediate value.

## A division of two ints is an int division

The conversion to float64 happens after the division, around a result that
has already lost its fraction. 3 / 4 is 0 before anything is multiplied.

## Convert first, then divide

Turn the operands into float64 before the division, so that it is a float
division.
