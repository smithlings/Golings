Hints for this exercise, from far to near. Take one at a time.

## Three stubs

Filter returns its input, MinTotal returns nil and Paid always says true.
All three need real bodies, and Filter is the one the other two plug into.

## Filter asks keep about each order

Loop over the orders, call keep on each one, and collect only those it
accepts, in the same order.

## The two predicates

Paid should report the order's own Paid field. MinTotal(min) returns a
function that takes an order and compares its Cents with min, keeping
orders that are equal to min as well.
