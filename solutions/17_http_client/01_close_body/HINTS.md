Hints for this exercise, from far to near. Take one at a time.

## Look at the early return after ReadAll
Fetch opens a response and then has more than one way out. Check what each
way out leaves behind.

## An open body holds the connection
The body is a stream on a live connection. Until it is closed, the client
cannot reuse or free that connection, and that is true on the error path too.

## Defer the close right after the error check
Once client.Get has returned without an error, the body is yours. Schedule
its close at that point, so ReadAll failing no longer skips it.
