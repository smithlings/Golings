Hints for this exercise, from far to near. Take one at a time.

## Two times

The log has the right number of lines, and they come at the right time. Only what they say
is old. Put a fmt.Println into line and into copyOne, and look at the order.

## What waits, and what does not?

defer writeLine(...) makes one call wait. How many calls are on that line? In normal code,
which of them runs first, and does defer change that?

## Let all of it wait

A function without arguments has nothing that could be worked out early. It uses the
variables around it when it runs, as in 04_functions/05.
