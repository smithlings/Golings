Hints for this exercise, from far to near. Take one at a time.

## Follow the error for a single bad order

Pick the order with weight 0 and trace it through Quote. See where it ends
up, and how far that is from the check that should have caught it.

## Check the failures first and return at once

Each requirement can be tested on its own, returning its error when it is
not met. What is left after all those returns is the normal case, with no
nesting.

## One check per error, then the calculation

Test for an empty country, then weight not positive, then weight over the
limit, then a missing rate, each with its own return. After those, work out
the cost and double it for express at the left margin.

## Total: ask what the caller gets

After the first bad order, the loop in Total goes on. Which error does the
caller see when two orders are bad, and which total comes with it? Skip a
cancelled order with continue, and return at the first error.
