Hints for this exercise, from far to near. Take one at a time.

## Look at which client sends the request

The test server answers only to its own client, and Healthy is handed one.
Check what Healthy does with it.

## http.Get always uses the default client

A function that calls http.Get cannot be given another client, a timeout or
a proxy, and it also ignores ctx. A request has to be built first so that a
context can be attached.

## Build the request with ctx and send it with client

Create the request with the context, the GET method and the full URL. Send
it with client.Do instead of http.Get, and keep the status check below as it
is. A cancelled context then ends the request with an error, without any more
code.
