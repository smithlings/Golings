Hints for this exercise, from far to near. Take one at a time.

## The blanks are as many as the rows

The number of empty titles equals the number of courses. Look at how the
result is created and where the real titles end up.

## Length and capacity are different

The result is made with a length of n, so it already holds n empty
strings, and append adds after them.

## Ask for room, not for elements

Create the slice with length zero and capacity n, so the count only sizes
the array and append fills it from the start.
