Hints for this exercise, from far to near. Take one at a time.

## Check the headers the client receives
The body is fine. Look at what the test says about Content-Type, in each of
the answers.

## Headers must be set before the status is sent
WriteHeader sends the status line and the headers together. A header set
after it is silently dropped.

## Swap two lines in writeJSON
Set Content-Type first, then call WriteHeader with the status, then encode
the body.
