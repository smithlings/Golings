Hints for this exercise, from far to near. Take one at a time.

## Run it with bad input
A normal request works. Try a request with no q, or a limit that is not a
number, and read what comes back.

## Query values are strings, and http.Error does not stop you
Get gives an empty string for a missing key, so you check for that yourself.
The limit needs strconv, and a failed or non-positive value is a 400. After
http.Error the function keeps running unless you return.

## Validate first, print last
Check q is not empty, then parse limit only when it was given and keep 10
otherwise. On each bad case call http.Error and return. Only the final
Fprintf may write a normal answer.
