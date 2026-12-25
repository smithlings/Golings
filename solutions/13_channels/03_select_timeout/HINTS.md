Hints for this exercise, from far to near. Take one at a time.

## Lookup waits as long as it takes

It receives from answers with nothing else to wake it, so a missing answer
blocks forever and ErrTimeout is never returned.

## select runs a case that is ready

Put the receive in one case and a timer channel in another:
time.After(d) returns a channel that receives once, after d. Whichever
becomes ready first decides what Lookup returns.

## Two cases, two return values

One case receives the answer and returns it with a nil error. The other
case receives from time.After with the given timeout and returns an empty
string and ErrTimeout.
