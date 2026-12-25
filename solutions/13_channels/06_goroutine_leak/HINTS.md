Hints for this exercise, from far to near. Take one at a time.

## Count the sends and the receives

There is one send per mirror and a single receive. Follow the losers: where
is each of them an hour later? Then follow a mirror that fails at once.

## Two different things keep a loser alive

One is the send. On a buffered channel, a send blocks only when the buffer is
full. The other is the download itself, which ends early only if the context
it was given ends.

## One place for every reply, and one way to stop

Give the channel room for all the replies. Derive a context that ends when
Fastest returns, and hand that one to fetch. Then receive until a reply is
good, at most once per mirror, and keep the errors on the way. With no mirrors there is
no error to keep, so make one.
