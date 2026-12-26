Hints for this exercise, from far to near. Take one at a time.

## Draw the clock of one request
Take the slowest request that is still allowed: a body that arrives over 14 seconds
and a save of 7. Write down when each limit starts and when it fires. The three
fields of http.Server and the limit for save are four different clocks.

## The server cuts, the handler answers
A client whose connection is cut by WriteTimeout sees EOF and not a 503. So the
limit for save belongs in the handler, as in 17_http_client/04_timeouts, and it has
to fire well before WriteTimeout does. WriteTimeout starts after the headers, so it
also has to leave room for a slow body. http.TimeoutHandler around everything counts
the body too, and the 8 seconds are for save alone.

## A limit that says it was reached
io.LimitReader reports the end of the body at the limit, just like a complete body.
You cannot tell the two apart afterwards. A json.Decoder stops even earlier, right
after the note, so it never sees what follows: read on until io.EOF, or read the whole
body first. net/http has a reader for request bodies that returns an error of its own
type once there is too much. Look for MaxBytes in go doc net/http.

## Look at the error before you choose the status
errors.AsType finds *http.MaxBytesError, and that is the 413. When save returns
an error, ask whether its context has run out: that is the 503, and any other error
stays a 500. For the headers and the body, http.Server has ReadHeaderTimeout and
ReadTimeout.
