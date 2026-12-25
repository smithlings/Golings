Hints for this exercise, from far to near. Take one at a time.

## Take the level off each line

The level is the first word. strings.Cut on a space gives it, and for a
blank line it is empty. Use the loop index to know the line number.

## A switch on the level

strings.Cut returns three values, and the switch needs only the first, so the statement in
front of the semicolon has _ for the other two.

One case for blank lines, one for WARN, one for ERROR and FATAL together,
and one for the line "EOF". The first error needs a start value of -1 and
should be set only once.

## Stopping at EOF

A break inside a switch only leaves the switch. Label the for loop and
break to the label in the EOF case. Remember that line numbers are 1-based
while the index is not.
