Hints for this exercise, from far to near. Take one at a time.

## There are two problems, and the test names both

Requests from other sites get through, and a plain GET deletes a note. Run
the test and see which cases fail for which reason.

## Protection exists in net/http, but ignores GET

http.NewCrossOriginProtection wraps a handler and answers 403 to
cross-origin unsafe requests. It lets GET, HEAD and OPTIONS pass, so a
delete reachable by GET stays open whatever you wrap it in.

## Change the method, the markup and the wrapper

Register the delete route for POST only, and change the page so each note
has a post form instead of a link. In Routes, wrap the mux with the
protection and add the admin origin as trusted, returning an error if adding
it fails.
