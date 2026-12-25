Hints for this exercise, from far to near. Take one at a time.

## Goroutines are left behind
The result is right, but run it many times and the number of goroutines keeps
growing. Look at what each one is doing when the function has already
returned.

## A send needs a receiver
FirstReply stops reading replies after the first success, and the channel has
no buffer. Every goroutine that answers later is stuck on its send forever.

## Make sure every send can finish
Give the channel room for one reply per mirror, so no goroutine waits for a
reader that has gone. Cancelling the context already tells the slow ones to
stop early.
