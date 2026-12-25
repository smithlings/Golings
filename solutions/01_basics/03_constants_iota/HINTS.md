Hints for this exercise, from far to near. Take one at a time.

## Let the compiler count

You do not need to write 0, 1, 2 and so on by hand. Inside a const block,
iota supplies the number for each line.

## Only the first line needs an expression

A line with no expression repeats the one above it, with iota one higher.
Give the first constant the type and iota, and leave the rest bare.

## The new level moves the others

With iota, a new line between Info and Warn is all that Notice needs. Warn and
Critical move up by one. Now look for a plain number in the rest of the file. It
meant Warn when it was written. What does it mean now?
