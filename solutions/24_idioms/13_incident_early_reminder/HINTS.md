Hints for this exercise, from far to near. Take one at a time.

## Make a table

One row for each time in the log, and next to it what the clock at home showed. Then
look at the bad days of both customers. What do these Sundays have in common, and which of them
were before the server moved?

## How long is a day?

Count the hours from nine o'clock on Saturday to nine o'clock on such a Sunday. Then
look in plan.go for the place where the code already knows the answer.

## Ask the calendar, not the stopwatch

The time package can work with dates as well as with amounts of time. time.Date takes a day,
an hour and a zone, and it also accepts day 32. Write down the date that you want, and let
the package find out how far away it is.

## The phone rings without a pause

In some countries the clocks jump at midnight. For a time that is missing, time.Date can then
give a moment on the evening before, so "tomorrow" need not be after now. Ask for the day after
it until it is.
