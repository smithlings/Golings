Hints for this exercise, from far to near. Take one at a time.

## What does the closure capture?

Look at which variable the returned function reads when it is called later,
and where that variable is declared in relation to the loop.

## One variable, shared

The closure reads a variable declared outside the loop. Every hook refers
to that same variable, and by the time the hooks run it holds whatever was
assigned last.

## Use the loop's own variable

The loop already gives each iteration its own copy of its variable. Let the
closure read that one directly, and drop the extra variable and the
assignment to it.
