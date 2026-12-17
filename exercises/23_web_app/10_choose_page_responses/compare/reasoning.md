The change adds responses that are not "a template with a status": a
redirect and a cookie.

{b} has one small helper, render, and a handler that needs something else
just calls what net/http offers: http.SetCookie, http.Redirect. The new
handler is a few lines and render is untouched.

{a} made the handler's answer a value, and serve is the only place that
writes it. That was tidy while every answer was a status, a template and
data. Now the value needs a redirect field and a cookies field, and serve
needs to know the order: cookies before the redirect, no body after it. The
next answer that does not fit, a download or a streamed report, adds
another field and another branch. Each field copies something net/http
already lets a handler do directly. The abstraction does not hide a
difficulty, it only renames the calls.

{a} is the better design when the change is about every page at once. Say
each page must now carry the signed-in user, a site title and the flash
message in the layout. {a} has one place that sees every response and can
add them; {b} would need every handler to pass them to render, or render
to grow arguments, and a handler that forgets would ship a bare page.

Neither is wrong. Ask whether the next change is about one more kind of
answer, or about something all answers share.
