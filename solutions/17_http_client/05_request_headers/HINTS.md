Hints for this exercise, from far to near. Take one at a time.

## The server rejects the request
The test server accepts only certain requests. Read its failure message to
see what it found missing.

## Headers go on req.Header before Do
The body is JSON, but nothing says so, and nothing says who is calling. Both
are request headers, and they must be set before client.Do runs.

## Content-Type and Authorization
Set Content-Type to application/json, and Authorization to the word Bearer, a
space, and the token. Put both where the placeholder comment is.
