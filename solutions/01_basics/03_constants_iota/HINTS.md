Hints for this exercise, from far to near. Take one at a time.

## Let the compiler count

You do not need to write 0, 1, 2 and so on by hand. Inside a const block,
iota supplies the number for each line.

## Only the first line needs an expression

A line with no expression repeats the one above it, with iota one higher.
Give the first constant the type and iota, and leave the rest bare.

## Why Critical is no longer 9

Once the numbers come from iota, Critical gets 4 by being the fifth line.
Keep the five names in the order Unknown, Debug, Info, Warn, Critical.
