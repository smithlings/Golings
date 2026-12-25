Hints for this exercise, from far to near. Take one at a time.

## Print d as well

Backoff puts min(d, limit) into the result. Print d next to it, for 60 attempts. An
int64 has 64 bits, and doubling moves all of them one place up. What is left of the
number when they have moved out at the top?

## Limit the variable, not the output

If d never grows above limit, it never gets too big for its type. Both the init
part and the post part of the loop set d, so look at both.

## Do Halvings(1) by hand

The condition decides whether the body runs once more. Which value of n should
stop the loop?
