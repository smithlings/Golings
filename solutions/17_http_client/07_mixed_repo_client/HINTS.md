Hints for this exercise, from far to near. Take one at a time.

## Build it from the header, step by step
Get is a stub. The header lists what the request and each status must do, so
work through that list in order.

## The request, then the status
Build the URL with url.JoinPath, escaping owner and name first because
JoinPath takes a slash inside them for a separator. Make a GET request with ctx, set the Accept
header, and send it with c.HTTP.Do. Close the body right after the error
check. Then switch on the status code.

## Wrap the sentinel with %w
For 404 return an error that wraps ErrNotFound using fmt.Errorf and %w, so
errors.Is finds it. For 200 decode the body into a Repo, and for anything
else name resp.Status in the error.
