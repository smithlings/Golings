Hints for this exercise, from far to near. Take one at a time.

## Two handlers are stubs
create and redirect both answer 501. The list handler shows how the locking
and the JSON output are done.

## create: validate, then store under the lock
Decode the body into a struct with the url field and parse it with
url.ParseRequestURI. Check the scheme is http or https and the host is not
empty, and answer 400 with a JSON error body otherwise. Only then lock, make
the code from nextID (strconv.FormatInt with base 36), increment it and
store the link.

## Header order, and redirect
Set Location before writeJSON sends the 201. For redirect, read the code with
r.PathValue, look it up under the lock, send 404 with http.NotFound if it is
missing, and otherwise use http.Redirect with the status for 302.
