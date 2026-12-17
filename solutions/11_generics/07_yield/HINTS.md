Hints for this exercise, from far to near. Take one at a time.

## The panic comes from the loop in the test that breaks

When the loop body stops early, the function you return is still running.
Look at what it does right after the loop body is done.

## yield has a result

It reports whether the consumer wants more. Once it returns false, calling
it again panics, and fetching further pages is wasted work.

## Check the result and leave

Use the value yield returns: if it says stop, return from the iterator
function at once.
