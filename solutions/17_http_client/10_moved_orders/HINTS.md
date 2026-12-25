Hints for this exercise, from far to near. Take one at a time.

## Compare the five codes

Look at the test for 301, 302 and 303 as the code is now. It prints the request that arrived at
the new address. Then look at what the test for 307 and 308 says.

## Where can you step in?

Run go doc net/http.Client and read about CheckRedirect. It is asked before each redirect,
and it sees the request that would come next. The special error http.ErrUseLastResponse
hands you the redirect itself as the answer. Looking at resp.Request afterwards is too late:
the client has then gone on, and perhaps nobody answered at the new address.

## The client is not yours

A field that you set on client changes it for everybody. An http.Client is a small struct,
and a copy of it has the same Transport, Jar and Timeout. If you set CheckRedirect on the
copy, two things are gone there: the function that the caller may have set, and the limit
that go doc describes for a client without one. Decide first whether the next request would
still be your order. Only if it is, call the caller's function, or put the limit back.

## If you ever add an Authorization header

Submit sends none. When a client follows a redirect, it leaves that header out if the next
address is on another host. The new address may then answer 401 although it got the order.
