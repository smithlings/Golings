Hints for this exercise, from far to near. Take one at a time.

## Follow one goroutine to its end

The test output lists symptoms, not causes. Pick one goroutine Publish
starts and ask what it is blocked on at each step, and what would let it
finish. Then do the same for a subscriber that never answers. The ideas you
need are from chapters 10, 13 and 17.

## Two waits that nothing ends

A send on the results channel waits for a reader, and Publish stops reading
at the first error. A request made without the caller's context waits for
the server however long that takes, whatever ctx says.

## Read every result, and pass ctx down

Give the channel room for every subscriber and collect all the errors
before returning them with errors.Join. In deliver, build the request with
http.NewRequestWithContext so it ends when ctx does.
