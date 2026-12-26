Hints for this exercise, from far to near. Take one at a time.

## Build the result slice first

Result i belongs to services[i], so make the slice at full length and let
each goroutine write only its own element. Set the Service names up front.

## Two waits, two different timers

Waiting for a free slot gives up when ctx is done. Running the check gets
its own context from context.WithTimeout, built from ctx, with cancel
called when the check finishes.

## Take a slot in a select

Use a buffered channel as a semaphore. For each service, select between
sending into it and ctx.Done(). If ctx is done, record ctx.Err() and skip
the service. After getting a slot, also check ctx.Err() before starting,
and hand the slot back if it is set: when a slot is free and ctx is done, both cases
are ready, and select picks one of them at random. Finish with a WaitGroup.
