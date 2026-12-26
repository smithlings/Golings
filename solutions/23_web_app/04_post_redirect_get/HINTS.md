Hints for this exercise, from far to near. Take one at a time.

## Check what the POST handler does after it saves

It writes a page straight from the POST, so a reload sends the form again.
The test follows the response the way a browser would and looks at where it
ends up.

## Answer with a redirect, not a page

net/http has a helper for redirects. The status you pass decides whether the
browser repeats the POST or switches to GET.

## Redirect to / with 303 See Other

After appending the entry, replace the render call with a redirect to "/"
using 303. Leave the empty-entry branch alone, since it must still show the
form with 422.
