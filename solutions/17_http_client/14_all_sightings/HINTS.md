Hints for this exercise, from far to near. Take one at a time.

## Two jobs

One job is to get a single page: send a request, look at the status, read the JSON, close
the body. The other is to go from page to page and yield. Give the first job a function of
its own that returns a page or an error. A defer in it runs when that page is done. In the
loop itself, a defer would wait until the whole iterator ends.

## What ends the list

Only one thing in API.md does. An empty page does not, and a failure does not either. The
loop has just one way to hear about a failure: the second value that you yield. Look at each
place where your code returns, and ask what the map would show then. And if a page has no list at
all, what does Decode leave in your slice?

## The cursor

A pointer to a string can tell null from a text. The cursor can hold & and +, which mean
something in an address, and so can the region. url.Values from net/url is a map of the
values of a query, and its Encode method writes them safely:

	query := url.Values{"region": {region}}

## The circle

Two cursors that are the same need not follow each other directly, so it is not enough to compare with the
last one. Keep all that came, and make that memory anew each time a loop begins.
