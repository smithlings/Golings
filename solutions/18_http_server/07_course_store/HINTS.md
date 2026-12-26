Hints for this exercise, from far to near. Take one at a time.

## Run the test with the race detector
The handlers work one request at a time. Run the test and read the race
report, which names the two goroutines and the lines.

## net/http runs each request in its own goroutine
All handlers share s.courses, and map writes at the same time are not safe.
Add a mutex to Store and hold it while a handler touches the map.

## Lock in every handler that touches the map
Put a sync.Mutex in Store, and lock it with a deferred unlock at the top of
list, create, get, update and remove. Build the response after the map work,
and keep the lock only as long as you need it.
