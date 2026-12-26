Hints for this exercise, from far to near. Take one at a time.

## Every resize starts at once

The code starts one goroutine per image with no limit at all, and limit
is never used. Look for where a goroutine could be made to wait.

## A buffered channel counts slots

A send takes a slot and blocks when the buffer is full. A receive frees
one. A channel of empty structs (struct{} takes no memory) with capacity
limit works as a semaphore: it lets limit goroutines in at once.

## Acquire inside the goroutine, release with defer

Make the channel before the loop, outside it. At the top of the function
passed to wg.Go, send to take a slot, and defer a receive to give it back
after resize returns.
