Hints for this exercise, from far to near. Take one at a time.

## Look at the status the client sees

The test for a missing note gets 200 although the handler calls
WriteHeader(404). Something in the handler runs before that call and
decides the status for it.

## The first write sends the status line

Executing a template writes to the ResponseWriter. The first write sends
the status line, with 200 if no status was set. A WriteHeader call after
that is too late.

## Swap two lines

In the not-found branch, call WriteHeader(http.StatusNotFound) before
executing missingPage.
