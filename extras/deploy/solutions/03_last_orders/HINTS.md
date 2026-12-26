Ask for one hint at a time. Each is closer to the answer than the one before.

## Draw a line for the time
Write on it: the signal, the end of Notice, Limit. Below it, draw who can still bring work: new requests, requests that
run, jobs. Each of them can be closed only when nothing can come any more from the one before.

## Notice
Between the signal and Shutdown there is a wait during which the server just goes on. Only the answer of /readyz changes, and it
has to change at once. The handler of /readyz can look at something that knows about the signal already.

## Limit
Make the ctx with the time limit at the moment of the signal, before you wait for Notice. Then Notice counts, and Shutdown and
Close share what is left. Shutdown gives up when this ctx ends, but it does not close the connections that are still busy. http.Server
has another method for that.
