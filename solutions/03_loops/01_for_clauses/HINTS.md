Hints for this exercise, from far to near. Take one at a time.

## Two values change together

Backoff needs a counter and a delay that both move on each step. The
header shows a for loop whose init and post parts set two variables at
once.

## Halvings has no counter to drive it

The number of halvings is not known in advance. It depends on n itself, so
a loop with only a condition fits better than a counted one.

## The pieces

For Backoff, start the counter at 0 and the delay at base, stop when the
counter reaches attempts, and double the delay in the post part. Append the
delay in the body. For Halvings, keep going while n is above 1, halve it,
and count each time.
