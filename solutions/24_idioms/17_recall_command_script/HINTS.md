Hints for this exercise, from far to near. Take one at a time.

## The script does not stop where it says quit

Run it on build, quit, deploy and see which commands come back. The quit
line itself is handled, but the lines after it are still looked at.

## What does break leave?

Inside a switch, break ends the switch statement, not the surrounding
loop, so the loop moves on to the next line.

## End the loop, or the function

Either name the loop with a label and break to it, or, since nothing
follows the loop, return the result straight away.
