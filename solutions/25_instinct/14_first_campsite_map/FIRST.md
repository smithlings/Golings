# First move: take the map out

A message from the owner of a campsite:

> On Tuesday we put the new map of the campsite on the website. Since then the whole
> site stands still two or three times a day. No page opens for a few minutes, then
> everything works again without anybody doing anything. The map is a huge picture,
> 6 MB, and I am sure that it is too much for our small server. Apart from the map, all
> pages are as they were in spring. They have the menu, the weather of the day and the
> free pitches. Could you take the map out again, or make it smaller?

You can run any of these checks. They do not cost the same, and one check can
decide what the next one is worth.

Checks:

a. Take the map out and see whether the site still stands still. (a week)
b. Save what every goroutine is doing, from the debug port, while the site stands still. (5 minutes, plus half a day until it happens)
c. Make the picture a tenth of its size and put it online. (half a day, plus a few days to see)
d. Read all the code that changed in Tuesday's release. (10 minutes)
e. Look in the web server's log at yesterday's standstill: which pages, when they began and when they ended. (2 minutes)

Causes:

1. The picture of the map fills the server's line, so nothing else gets through.
2. A lock that one request keeps for a long time.
3. Database connections that are all in use, so that every page queues for one.
4. The processor is busy, because the map is drawn again for each visitor.

Before each move, write what you expect to see. Then write the letter of one check,
and the runner shows what it returns. Take as many moves as you need, and name the
cause when you are sure.

## Move 1

Expect: nearly all goroutines are stuck in the same line
Check: b

## Move 2

Expect:
Check:

## Move 3

Expect:
Check:

## Move 4

Expect:
Check:

## Move 5

Expect:
Check:

## Cause

Cause: 2

## Next time
