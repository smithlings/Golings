Hints for this exercise, from far to near. Take one at a time.

## Four functions, four conversions

Each of them does a conversion that Go accepts but that does not mean
what the author hoped. Find which line in each does the converting.

## What the conversions really do

Converting an integer to a string treats the number as a code point, not as
digits. Atoi's error is thrown away with the blank identifier. And dividing
two ints truncates before the result becomes a float.

## Use the right tool

strconv has a function that turns an int into its digits. For ParsePort,
return what Atoi returns, error included. For Average, convert before you
divide, not after. For ToWire, compare the int with both ends of the range
first. After the conversion it is too late: every uint16 is in range.
