Hints for this exercise, from far to near. Take one at a time.

## Two mistakes, not one

One of them moves a single day into the wrong month. The other one carries that on into all
later months. Repair the second one first. Then the first is easier to see.

## The last day of a month

Nobody has to know how many days February has. time.Date also counts backwards: day 0 of
a month is the last day of the one before. So you can know the right day before you ask
for it, and nothing runs over the end of a month.

## A test about clocks that jump fails

Then you probably make a moment first, look at its day, and correct it. But the day can
also differ because the clocks jumped at midnight, and not because the month was short. Find
year, month and day as plain numbers, and call time.Date once for the payment.
