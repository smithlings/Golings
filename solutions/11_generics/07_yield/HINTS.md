Hints for this exercise, from far to near. Take one at a time.

## The panic comes from a loop that breaks

When the loop body stops early, the function you return is still running.
Follow it from the yield that returned false. Which lines run next?

## break ends one loop

The break in Rows leaves the loop over the rows of one page. The loop over the
pages goes on. The branch for the error has the same question to answer: what
runs after its yield?

## Leave the function, and keep the state inside

Return from the iterator function as soon as yield says stop, and after an
error. Declare the offset inside that function, so that each loop gets its
own. A size below 1 never makes progress, so check it before the first fetch.
