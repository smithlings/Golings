Hints for this exercise, from far to near. Take one at a time.

## NotifyAll has no way to know the sends are done

Look at what happens at the end of the function. It starts the
goroutines and then returns without any link back to them. A sync.WaitGroup
is such a link.

## A WaitGroup counts goroutines

Each started goroutine is registered with the group, and Wait blocks until
every one has finished. wg.Go registers and starts in one call.

## Start with wg.Go, then wait once

Declare a sync.WaitGroup, replace the go statement in the loop with wg.Go
around a closure that calls send for this user, and call Wait after the
loop, not inside it.
