Hints for this exercise, from far to near. Take one at a time.

## Two limits are missing
The test checks the client and the call separately. Neither the client nor
the request has a limit right now.

## Client timeout and request context are different
http.Client.Timeout caps every request the client makes, and its zero value
means forever. Ping takes a ctx, but client.Get never sees it.

## Set the field, then build the request with ctx
Give NewClient's client a Timeout of ten seconds. In Ping, build the request
with http.NewRequestWithContext and send it with client.Do instead of
client.Get.
