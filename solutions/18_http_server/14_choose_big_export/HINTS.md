Hints for this exercise, from far to near. Take one at a time.

## Look at the failed download with the eyes of the browser

It sees a status, headers and bytes. Which of them did the visitor get in the test that
fails, and which one could have told the browser that something was missing?

## Find the moment when the status goes out

The first Write sends it. Mark that place in your code, and ask for each error whether it
can come before it, after it, or both. A year with one booking may behave differently from
one with 20,000, because net/http collects the first few kilobytes.

## Two ways out

Either no byte leaves the program before the Source has given the last booking, or some do,
and then a late error has to be visible in another way. The header names it. Both are
fine for 3,000 bookings.
