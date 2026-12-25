Hints for this exercise, from far to near. Take one at a time.

## The counts go wrong under load
One request at a time everything is fine. Run the test with many requests at
once and read what the race report names.

## Every request has its own goroutine
Middleware and Stats both touch t.seen, from many goroutines at once.
Something must make them take turns.

## Guard the map with a mutex
Add a sync.Mutex to Tracker. Lock it around the increment in Middleware, and
around the encoding of the map in Stats.
