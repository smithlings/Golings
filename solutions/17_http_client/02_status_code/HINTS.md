Hints for this exercise, from far to near. Take one at a time.

## A reply is not the same as success
Run the test and read what the 503 case gets back. Think about what
client.Get counts as a failure.

## The verdict is on the response
Whether the server was happy is not in err. It is in resp.StatusCode and
resp.Status, which Quote never looks at.

## Compare the status before reading the body
After the error check, return early with an error built from resp.Status when
the code is not 200 OK. Return no quote in that case.
