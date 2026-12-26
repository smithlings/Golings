Hints for this exercise, from far to near. Take one at a time.

## Follow the first bid

The page asks, nothing has been sold yet, and the handler waits in `<-more`. What has the
browser got at that moment? And after the first bid?

## Send what is written

Set the Content-Type before the first byte, and write each event with its id, its data and
the empty line. Then flush in each round of the loop before it waits, also when there was
no bid. That starts the answer.

## Where to begin

`last` always begins at 0. The browser says what it has in the header Last-Event-ID, a text.
strconv.Atoi gives an error when it is missing or no number, and then 0 is right.
After does the rest.

## Two things can happen while the handler waits

A new bid comes, or the browser leaves. The second one ends `r.Context()`. Wait for both in
one select.
