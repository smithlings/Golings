Ask for one hint at a time. Each is closer to the answer than the one before.

## Two questions, two answers
Take the table line by line, and write next to each line whether a new start would help. Then you see which
function has to know what. The two have hardly anything in common, so they do not need a common function.

## What the Health has to remember
It needs to know whether the program has started, whether it is stopping, and when the worker came round last. Started counts
as a first round, or the worker would be late at once. Several goroutines read and write this at the same time. If you
take a lock for it, hold it only for the look, and not while you wait for somebody.

## A database that keeps silent
ping stops when its ctx ends, so give it one that ends in time: context.WithTimeout, a little below a second, made from the
ctx of the request. The answer needs no text of the error. One word such as "database" tells the person who looks where to go on.
