Hints for this exercise, from far to near. Take one at a time.

## Run the test with two bad fields

Compare the error text with what the test wants. Count the lines.

## Look at what happens after the first mistake

The function is meant to check every field, then return what it found. A
return in the middle ends the check early.

## Collect, then join

Gather every mistake in a slice while going through the fields, and turn
the slice into one error at the end. The standard library can join several
errors into one that still answers errors.Is for each of them.
