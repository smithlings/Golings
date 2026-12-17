Hints for this exercise, from far to near. Take one at a time.

## Rows and seats are two counts

Seats needs one loop inside another, one over rows and one over seats per
row. Both can be range over an int, which gives 0, 1, 2 and so on.

## Turn the counts into labels

The loop values start at 0, but rows are numbered from 1. Seat letters
start at 'A': add the seat index to it. %c prints a rune.

## Banner

Loop width times without using the loop value, and add "=" to a string
each time. A width of zero or less runs the loop zero times, so no special
case is needed.
