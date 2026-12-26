Hints for this exercise, from far to near. Take one at a time.

## Find the input that breaks the client

Run the test and note which cases fail. The encoded text for them is not
a JSON array, so the JavaScript client cannot call .map on it.

## Only one of the two functions fails

Compare how Filter and Map create the slice they return. They differ on
what the caller gets when there is nothing to return.

## A slice with no elements is not always the same value

A declared slice that never gets an append is nil, and the JSON encoder
writes nil differently from an empty one. Create the result in Filter so
it is never nil, the way Map does.
