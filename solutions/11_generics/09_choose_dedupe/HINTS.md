Hints for this exercise, from far to near. Take one at a time.

## Run the tests and see which function fails

One of the two functions passes. Compare the failing one with the one that
works, line by line.

## The loop remembers what it has seen

Both functions keep a map of values already met and skip a value found in
it. A value can only be skipped if it was put in the map the first time.

## One line is missing in the ID loop

After the check for a repeat, the tag loop records the value. The ID loop
does not, so the map stays empty and nothing is ever a repeat.
