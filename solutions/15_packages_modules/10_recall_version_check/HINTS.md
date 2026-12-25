Hints for this exercise, from far to near. Take one at a time.

## Some lines are shorter than others
The libraries of this year all pass. Compare their go lines with one from 2019, and
walk through the function with both.

## Read the condition from the left
The panic names an index and a length. One line both uses that index and asks about
the length. In which order does it do that?

## Ask first, then look
Turn the two sides of the && round. With the length on the left, numbers[2] is only
read when there is a third number.
