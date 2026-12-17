Hints for this exercise, from far to near. Take one at a time.

## Total gives back a constant

The background goroutine computes the sum and sends it, but the function
returns before it ever uses what was sent. Look at the last line.

## A receive waits for the send

Receiving from the channel blocks until the goroutine sends, and it hands
over the value. That also makes the goroutine finish before you go on.

## Return what comes out of sums

Replace the constant in the final return with a receive from the channel.
No WaitGroup is needed.
