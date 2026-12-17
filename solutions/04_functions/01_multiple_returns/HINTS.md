Hints for this exercise, from far to near. Take one at a time.

## The panic is on the first line

Split divides before it asks whether the division makes sense. Think about
which values of ways must never reach the division.

## Return early

An early return with all three results set is how Go handles a bad input.
The error is the package-level value declared above the function.

## The check

At the top of Split, test whether ways is zero or negative. If so, return
zero for both amounts and ErrZeroWays. The existing return stays as it is.
