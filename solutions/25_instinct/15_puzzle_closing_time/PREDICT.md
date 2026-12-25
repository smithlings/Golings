# Before you write code

This is a puzzle: the way to the answer is not given. Everything you need was in an
earlier chapter, or is in the header. Write your answer under each question and save. The runner does not
run the tests until every question has an answer. It keeps your first answers, so you
can compare them with ours when you are done.

## At which moment is an order promised?

When Accept returns nil, or more exactly: at the step after which it can only return nil. In
our solution that is k.orders <- order.

A customer who waits for a free place has no promise yet. So he can be sent home when the shop
closes, and he can go home when he likes. That separates the two halves of Accept: first it
waits, without a promise and without a lock, and then it promises, without waiting.

## Which two steps must not cross, and what happens when they do?

"The shop is still open, so I say yes" and "from now on no more orders".

Accept looks and sees an open shop. Close now closes it, and the cook looks into the queue one
last time, finds it empty and goes home. Then Accept puts its order into the queue and says
yes. The queue even has room. Nobody will ever look into it again.

If Close closes the channel of the orders, the same crossing is louder: Accept sends on a
closed channel, and the program stops. A mark that is closed or an atomic.Bool does not
help, however early Accept looks at it. Looking and promising have to be one step, under the
same lock as closing (12_goroutines/02), or both done by a single goroutine.

## Your first idea is probably a lock around Accept and another around Close. All places are taken, one customer waits, and the shop closes. What happens?

If the customer holds the lock while he waits for a place, Close cannot get it. The cook is
busy, no place gets free, and the limit has not even begun to count. A lock is only for steps
that never wait.

So he waits before the lock, on three things at once: a free place, the end of his ctx, and
a channel that Close closes (13_channels/03 and 13_channels/02).

## What do you tell the owner when the time is up?

Every order that has a promise and is not finished: those in the queue, and the one on the stove
too. It is easy to forget, because it is in no list any more.

The cook has to stop for that, so his ctx ends. It is a ctx of the Kitchen, with a limit that
begins when the shop closes. The ctx of a customer would be the wrong one.

## Ready? Write yes below once your answers are final.
yes
