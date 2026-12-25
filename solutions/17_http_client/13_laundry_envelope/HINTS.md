Hints for this exercise, from far to near. Take one at a time.

## What stays the same, and what changes?
Compare the wrapper of a list with the wrapper of one card. Only the data has another type,
so that is the type parameter of the struct. Get then decodes into the wrapper for its own
T, and Machines and Card are one line each. Go cannot tell from the arguments which T you
want, so the caller writes it: `Get[Card](ctx, c, path)`. Get is a function and not a method of Client,
because before Go 1.27 a method could not have a type parameter of its own.

## Sent, or not sent?
A plain field looks the same for a zero, for null and for a missing key. A pointer field
stays nil if the key is null or missing, and points to a value if one was sent. You need to
know that about the error, and about the data as well.

## Which question comes first?
Ask in this order. Was the answer JSON at all? If not, only the status is left to report. Did
the company send an error? Is the status 200? Is there data? If you look at the status
first, you lose the code and the request id of an error that came with a 404.

## An *APIError has two sources
The code and the message come out of the JSON. The status is in the response and the request
id is in meta, so copy both into the APIError before you return it. Return it only inside
the if that found it, and write nil yourself at the end: a nil *APIError that is returned as
an error is not nil, as in 09_interfaces/06.
