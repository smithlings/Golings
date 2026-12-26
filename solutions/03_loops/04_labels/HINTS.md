Hints for this exercise, from far to near. Take one at a time.

## Which loop does break leave?

In both functions the break leaves less than you want. Ask in each case
what the innermost thing it sits in is.

## Name the thing to leave

FirstFree has a break in the inner loop, so the outer loop carries on and
overwrites the answer. In CountBeforeEnd the break is in a switch, so it
only ends the switch. A label in front of a loop lets break name that loop.

## Put labels on the for statements

Add a label line before the outer for in FirstFree and before the for in
CountBeforeEnd, and use break with that label in the right place. In
CountBeforeEnd the counting after the switch must not run for "END".
