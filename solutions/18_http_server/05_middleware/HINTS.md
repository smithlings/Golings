Hints for this exercise, from far to near. Take one at a time.

## The header is there, the ID is not
The response header gets set. The test fails on what the next handler sees.
Follow the context from where it is made to where it is read.

## A request is not changed in place
r.WithContext returns a new request and leaves r as it was. The code builds
that new request and then throws it away.

## Keep the result and pass it on
Assign the value of r.WithContext(ctx) to a variable, and give that request
to next.ServeHTTP.
