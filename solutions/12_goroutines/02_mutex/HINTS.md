Hints for this exercise, from far to near. Take one at a time.

## Run it with -race and read the report

The report points at a map access in Hit, in Count or in both. Several
goroutines touch the same map and at least one of them writes.

## One mutex, held for every access

A sync.Mutex lets one goroutine through at a time. It guards the map only
if every reader and every writer takes it, so Count needs it too.

## Put the mutex in the struct and defer the unlock

Add a mutex field next to counts. In both methods, lock first and then
defer the unlock on the next line, so the lock is released on every path.
